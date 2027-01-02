package skillinstall

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Ref: Go 1.25 os.Root. Root confines operations, but follows in-root links;
// explicit Lstat checks are therefore still necessary. Concurrent hostile
// ancestor replacement is outside this same-user installer's guarantee.
type disk struct {
	root                      *os.Root
	base, target, state, lock string
	hook                      func(string) error
}

func openDisk(p Paths, hook func(string) error) (*disk, error) {
	anchor := p.Base
	for {
		rel, e := filepath.Rel(anchor, p.Target)
		if e == nil && filepath.IsLocal(rel) {
			break
		}
		parent := filepath.Dir(anchor)
		if parent == anchor {
			return nil, fmt.Errorf("target and home must be on the same volume")
		}
		anchor = parent
	}
	root, e := os.OpenRoot(anchor)
	if e != nil {
		return nil, e
	}
	base, _ := filepath.Rel(anchor, p.Base)
	target, _ := filepath.Rel(anchor, p.Target)
	d := &disk{root: root, base: base, target: target, state: filepath.Join(base, ".telnyx-skill-installer"), lock: filepath.Join(filepath.Dir(target), ".telnyx-cli.install.lock"), hook: hook}
	if e = d.safePath(target); e == nil {
		e = d.safePath(filepath.Join(d.state, "backups"))
	}
	if e != nil {
		root.Close()
		return nil, e
	}
	return d, nil
}

func (d *disk) step(ctx context.Context, s string) error {
	if e := ctx.Err(); e != nil {
		return e
	}
	if d.hook != nil {
		return d.hook(s)
	}
	return nil
}
func (d *disk) safePath(path string) error {
	parts := strings.Split(filepath.Clean(path), string(filepath.Separator))
	cur := "."
	for i, part := range parts {
		cur = filepath.Join(cur, part)
		info, e := d.root.Lstat(cur)
		if os.IsNotExist(e) {
			return nil
		}
		if e != nil {
			return e
		}
		if info.Mode()&os.ModeSymlink != 0 || (!info.IsDir() && i < len(parts)-1) {
			return fmt.Errorf("unsafe path component: %s", cur)
		}
	}
	return nil
}
func (d *disk) safeTree(path string) error {
	return fs.WalkDir(d.root.FS(), filepath.ToSlash(path), func(p string, entry fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !entry.IsDir() && !entry.Type().IsRegular() {
			return fmt.Errorf("unsafe object: %s", p)
		}
		return nil
	})
}
func (d *disk) markers() error {
	for _, path := range []string{d.lock, filepath.Join(d.state, "journal.json")} {
		if _, e := d.root.Lstat(path); e == nil {
			return fmt.Errorf("recovery required: inspect %s; do not remove an active lock or journal; --force does not override it", filepath.Join(d.root.Name(), path))
		} else if !os.IsNotExist(e) {
			return e
		}
	}
	return nil
}
func (d *disk) write(ctx context.Context, path string, data []byte, mode fs.FileMode) error {
	if e := d.step(ctx, "stage-write"); e != nil {
		return e
	}
	f, e := d.root.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if e != nil {
		return e
	}
	_, e = f.Write(data)
	if e == nil {
		e = d.step(ctx, "flush")
	}
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e == nil {
		e = closeErr
	}
	// Only remove a file that this invocation successfully created exclusively.
	if e != nil {
		if cleanup := d.root.Remove(path); cleanup != nil {
			return fmt.Errorf("%w; cleanup failed for %s: %v", e, path, cleanup)
		}
	}
	return e
}
func (d *disk) verify(path string, b Bundle, receipt []byte) error {
	skill, e := d.root.ReadFile(filepath.Join(path, "SKILL.md"))
	if e != nil {
		return e
	}
	rec, e := d.root.ReadFile(filepath.Join(path, ".telnyx-install.json"))
	if e != nil {
		return e
	}
	if !bytes.Equal(skill, b.Skill) || !bytes.Equal(rec, receipt) {
		return fmt.Errorf("readback mismatch")
	}
	return nil
}

func (d *disk) publish(ctx context.Context, b Bundle, o Options, status string) (backupPath string, err error) {
	if err = d.root.MkdirAll(filepath.Dir(d.target), 0755); err != nil {
		return
	}
	lock, err := d.root.OpenFile(d.lock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", fmt.Errorf("installer lock exists or cannot be acquired: %w", err)
	}
	if err = lock.Close(); err != nil {
		return
	}
	retain := false
	defer func() {
		if !retain {
			if e := d.root.Remove(d.lock); e != nil && err == nil {
				err = e
			}
		}
	}()
	if err = d.safePath(d.target); err != nil {
		return
	}
	if err = d.safePath(d.state); err != nil {
		return
	}
	if _, e := d.root.Lstat(filepath.Join(d.state, "journal.json")); e == nil {
		return "", fmt.Errorf("recovery required: journal exists")
	} else if !os.IsNotExist(e) {
		return "", e
	}
	status, err = inspect(d.root, d.target, b, o)
	if err != nil {
		return
	}
	if status == "unchanged" {
		return "", nil
	}
	if err = d.root.MkdirAll(d.state, 0700); err != nil {
		return
	}
	if err = d.root.Chmod(d.state, 0700); err != nil {
		return
	}
	id := rand.Text()
	stage := filepath.Join(d.state, "stage-"+id)
	if err = d.root.Mkdir(stage, 0755); err != nil {
		return
	}
	defer func() {
		if !retain {
			if e := d.root.RemoveAll(stage); e != nil && err == nil {
				err = e
			}
		}
	}()
	receipt, _ := json.MarshalIndent(Receipt{Source: b.Source, Installer: "telnyx", CLIVersion: o.Version, Agent: o.Agent, Scope: o.Scope}, "", "  ")
	if err = d.write(ctx, filepath.Join(stage, "SKILL.md"), b.Skill, 0644); err != nil {
		return
	}
	if err = d.write(ctx, filepath.Join(stage, ".telnyx-install.json"), receipt, 0644); err != nil {
		return
	}
	if err = d.verify(stage, b, receipt); err != nil {
		return
	}
	// A hardlink of OUR exclusive lock is a non-destructive same-filesystem probe.
	// No user file is linked/copied. Unsupported filesystems fail closed.
	probe := filepath.Join(stage, "filesystem-probe")
	if err = d.step(ctx, "cross-filesystem"); err != nil {
		return
	}
	if err = d.root.Link(d.lock, probe); err != nil {
		return "", fmt.Errorf("target and state must support hardlinks on the same filesystem; choose a project/home on one filesystem: %w", err)
	}
	if err = d.root.Remove(probe); err != nil {
		return
	}
	backup := filepath.Join(d.state, "backups", id, "telnyx-cli")
	if status == "replace" {
		// Root confinement permits in-root links. Check every existing backup
		// component with Lstat before creating directories or moving user data.
		if err = d.safePath(backup); err != nil {
			return
		}
		if err = d.root.MkdirAll(filepath.Dir(backup), 0700); err != nil {
			return
		}
	}
	journal := filepath.Join(d.state, "journal.json")
	record, _ := json.Marshal(map[string]any{"schema_version": 1, "target": d.target, "staged": stage, "backup": backup, "root": d.root.Name()})
	if err = d.write(ctx, journal, record, 0600); err != nil {
		// Never remove a journal whose exclusive creation failed (another target
		// may share the same state directory). write cleans up its own partial file.
		if _, left := d.root.Lstat(journal); !os.IsNotExist(left) {
			retain = true
			err = fmt.Errorf("%w; recovery required: inspect journal %s", err, filepath.Join(d.root.Name(), journal))
		}
		return
	}
	moved, published := false, false
	defer func() {
		if err != nil {
			if moved || published {
				rollbackErr := d.step(context.Background(), "rollback")
				if rollbackErr == nil && published {
					rollbackErr = d.root.Rename(d.target, stage)
				}
				if rollbackErr == nil && moved {
					rollbackErr = d.root.Rename(backup, d.target)
				}
				if rollbackErr != nil {
					retain = true
					err = fmt.Errorf("%w; recovery required: rollback failed (%v); journal %s, backup %s, staged %s", err, rollbackErr, filepath.Join(d.root.Name(), journal), filepath.Join(d.root.Name(), backup), filepath.Join(d.root.Name(), stage))
					return
				}
			}
		}
		if e := d.root.Remove(journal); e != nil {
			retain = true
			err = fmt.Errorf("recovery required: cannot remove journal %s: %v", journal, e)
		}
	}()
	if status == "replace" {
		if err = d.step(ctx, "backup-rename"); err != nil {
			return
		}
		if err = d.root.Rename(d.target, backup); err != nil {
			return
		}
		moved = true
		backupPath = filepath.Join(d.root.Name(), backup)
	}
	if err = d.step(ctx, "publish-rename"); err != nil {
		return
	}
	if err = d.root.Rename(stage, d.target); err != nil {
		return
	}
	published = true
	if err = d.step(ctx, "readback"); err != nil {
		return
	}
	err = d.verify(d.target, b, receipt)
	return
}
