package skillinstall

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPermissionDenied(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix mode denial is not Windows ACL coverage")
	}
	if os.Geteuid() == 0 {
		t.Skip("root bypasses Unix write permissions")
	}
	base := t.TempDir()
	if e := os.Chmod(base, 0555); e != nil {
		t.Fatal(e)
	}
	defer os.Chmod(base, 0755)
	o := Options{Agent: "codex", Scope: "project", CWD: base, Version: "test"}
	if _, e := Install(context.Background(), o); e == nil {
		t.Fatal("installed in nonwritable base")
	}
	entries, e := os.ReadDir(base)
	if e != nil || len(entries) != 0 {
		t.Fatal("partial install", entries, e)
	}
}

func TestUnsafePathsAndRecoveryMarkers(t *testing.T) {
	for _, kind := range []string{"parent-link", "target-link", "content-link", "state-link", "lock", "journal", "parent-file"} {
		t.Run(kind, func(t *testing.T) {
			base := t.TempDir()
			outside := t.TempDir()
			o := Options{Agent: "codex", Scope: "project", CWD: base, Force: true, Version: "test"}
			target := filepath.Join(base, ".agents", "skills", "telnyx-cli")
			if e := os.MkdirAll(filepath.Dir(target), 0755); e != nil {
				t.Fatal(e)
			}
			link := func(a, b string) {
				if e := os.Symlink(a, b); e != nil {
					t.Fatal(e)
				}
			}
			switch kind {
			case "parent-link":
				os.Remove(filepath.Dir(target))
				link(outside, filepath.Dir(target))
			case "target-link":
				link(outside, target)
			case "content-link":
				os.Mkdir(target, 0755)
				link(outside, filepath.Join(target, "linked"))
			case "state-link":
				link(outside, filepath.Join(base, ".telnyx-skill-installer"))
			case "lock":
				os.WriteFile(filepath.Join(filepath.Dir(target), ".telnyx-cli.install.lock"), []byte("stale"), 0600)
			case "journal":
				os.Mkdir(filepath.Join(base, ".telnyx-skill-installer"), 0700)
				os.WriteFile(filepath.Join(base, ".telnyx-skill-installer", "journal.json"), []byte("stale"), 0600)
			case "parent-file":
				os.Remove(filepath.Dir(target))
				os.WriteFile(filepath.Dir(target), []byte("file"), 0600)
			}
			if _, e := Install(context.Background(), o); e == nil {
				t.Fatal("accepted unsafe " + kind)
			}
			entries, _ := os.ReadDir(outside)
			if len(entries) != 0 {
				t.Fatal("wrote outside")
			}
		})
	}
}

// Exercise path validation only: no installation or replacement is performed.
func TestOpenDiskRejectsBackupDirectorySymlinks(t *testing.T) {
	for _, kind := range []string{"relative", "absolute"} {
		t.Run(kind, func(t *testing.T) {
			base := t.TempDir()
			state := filepath.Join(base, ".telnyx-skill-installer")
			ordinary := filepath.Join(base, "ordinary-directory")
			for _, dir := range []string{state, ordinary} {
				if err := os.Mkdir(dir, 0700); err != nil {
					t.Fatal(err)
				}
			}
			linkTarget := ordinary
			if kind == "relative" {
				var err error
				linkTarget, err = filepath.Rel(state, ordinary)
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(linkTarget, filepath.Join(state, "backups")); err != nil {
				t.Fatal(err)
			}
			d, err := openDisk(Paths{Base: base, Target: filepath.Join(base, "target")}, nil)
			if d != nil {
				d.root.Close()
			}
			if err == nil || !strings.Contains(err.Error(), "unsafe path component") {
				t.Fatalf("expected explicit symlink refusal, got %v", err)
			}
			entries, err := os.ReadDir(ordinary)
			if err != nil || len(entries) != 0 {
				t.Fatalf("path validation changed directory: %v, %v", entries, err)
			}
		})
	}
}

func TestBackupPathComponentValidation(t *testing.T) {
	components := []string{".telnyx-skill-installer", "backups", "fixture-id", "telnyx-cli"}
	for index, component := range components {
		for _, kind := range []string{"relative", "absolute"} {
			t.Run(component+"/"+kind, func(t *testing.T) {
				base := t.TempDir()
				root, err := os.OpenRoot(base)
				if err != nil {
					t.Fatal(err)
				}
				defer root.Close()
				d := &disk{root: root}
				ordinary := filepath.Join(base, "ordinary-directory")
				if err = os.Mkdir(ordinary, 0700); err != nil {
					t.Fatal(err)
				}
				link := filepath.Join(base, filepath.Join(components[:index+1]...))
				if err = os.MkdirAll(filepath.Dir(link), 0700); err != nil {
					t.Fatal(err)
				}
				linkTarget := ordinary
				if kind == "relative" {
					linkTarget, err = filepath.Rel(filepath.Dir(link), ordinary)
					if err != nil {
						t.Fatal(err)
					}
				}
				if err = os.Symlink(linkTarget, link); err != nil {
					t.Fatal(err)
				}
				if err = d.safePath(filepath.Join(components...)); err == nil || !strings.Contains(err.Error(), "unsafe path component") {
					t.Fatalf("expected symlink refusal at %s, got %v", component, err)
				}
				entries, err := os.ReadDir(ordinary)
				if err != nil || len(entries) != 0 {
					t.Fatalf("path validation changed directory: %v, %v", entries, err)
				}
			})
		}
	}
	t.Run("normal-and-missing-components", func(t *testing.T) {
		root, err := os.OpenRoot(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		d := &disk{root: root}
		path := filepath.Join(components...)
		if err = d.safePath(path); err != nil {
			t.Fatal(err)
		}
		if err = root.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
		if err = d.safePath(path); err != nil {
			t.Fatal(err)
		}
	})
}

func TestBackupParentSymlinkRefused(t *testing.T) {
	base := t.TempDir()
	o := Options{Agent: "codex", Scope: "project", CWD: base, Version: "test"}
	r, e := Install(context.Background(), o)
	if e != nil {
		t.Fatal(e)
	}
	file := filepath.Join(r.Target, "SKILL.md")
	if e = os.WriteFile(file, []byte("local"), 0644); e != nil {
		t.Fatal(e)
	}
	elsewhere := filepath.Join(base, "unrelated")
	if e = os.Mkdir(elsewhere, 0755); e != nil {
		t.Fatal(e)
	}
	if e = os.Symlink(elsewhere, filepath.Join(base, ".telnyx-skill-installer", "backups")); e != nil {
		t.Fatal(e)
	}
	o.Force = true
	if _, e = Install(context.Background(), o); e == nil {
		t.Fatal("accepted symlink backup parent")
	}
	data, e := os.ReadFile(file)
	if e != nil || string(data) != "local" {
		t.Fatal("changed old target", e)
	}
	entries, e := os.ReadDir(elsewhere)
	if e != nil || len(entries) != 0 {
		t.Fatal("wrote through backup symlink", entries, e)
	}
}

func TestJournalWriteFailureCleansRecoveryMarkers(t *testing.T) {
	o := Options{Agent: "codex", Scope: "project", CWD: t.TempDir(), Version: "test"}
	flushes := 0
	_, e := install(context.Background(), o, func(step string) error {
		if step == "flush" {
			flushes++
			if flushes == 3 {
				return errors.New("journal flush failed")
			}
		}
		return nil
	})
	if e == nil {
		t.Fatal("expected failure")
	}
	if _, e = Install(context.Background(), o); e != nil {
		t.Fatalf("pre-publication failure left unusable recovery state: %v", e)
	}
}

func TestConcurrentInstallLock(t *testing.T) {
	o := Options{Agent: "codex", Scope: "project", CWD: t.TempDir(), Version: "test"}
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		first := true
		_, e := install(context.Background(), o, func(step string) error {
			if step == "stage-write" && first {
				first = false
				close(entered)
				<-release
			}
			return nil
		})
		done <- e
	}()
	<-entered
	_, e := Install(context.Background(), o)
	close(release)
	if first := <-done; first != nil {
		t.Fatal(first)
	}
	if e == nil || !strings.Contains(e.Error(), "recovery") {
		t.Fatal("concurrent installer bypassed lock", e)
	}
	if r, e := Install(context.Background(), o); e != nil || r.Status != "unchanged" {
		t.Fatal(r, e)
	}
}

func TestCancellationAndCrossFilesystem(t *testing.T) {
	for _, point := range []string{"cancel", "cross-filesystem"} {
		t.Run(point, func(t *testing.T) {
			o := Options{Agent: "codex", Scope: "project", CWD: t.TempDir(), Version: "test"}
			r, e := Install(context.Background(), o)
			if e != nil {
				t.Fatal(e)
			}
			file := filepath.Join(r.Target, "SKILL.md")
			if e = os.WriteFile(file, []byte("local"), 0644); e != nil {
				t.Fatal(e)
			}
			o.Force = true
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if point == "cancel" {
				cancel()
			}
			_, e = install(ctx, o, func(step string) error {
				if step == "cross-filesystem" {
					return errors.New("different filesystem")
				}
				return nil
			})
			if e == nil {
				t.Fatal("expected refusal")
			}
			data, e := os.ReadFile(file)
			if e != nil || string(data) != "local" {
				t.Fatal("old content changed", e)
			}
		})
	}
}

func TestTransactionFailureRollback(t *testing.T) {
	for _, point := range []string{"stage-write", "flush", "backup-rename", "publish-rename", "readback", "rollback"} {
		t.Run(point, func(t *testing.T) {
			o := Options{Agent: "cursor", Scope: "project", CWD: t.TempDir(), Version: "test"}
			r, e := Install(context.Background(), o)
			if e != nil {
				t.Fatal(e)
			}
			file := filepath.Join(r.Target, "SKILL.md")
			os.WriteFile(file, []byte("local"), 0644)
			o.Force = true
			hook := func(step string) error {
				if step == point || (point == "rollback" && step == "readback") {
					return errors.New("injected " + step)
				}
				return nil
			}
			_, e = install(context.Background(), o, hook)
			if e == nil {
				t.Fatal("failure reported success")
			}
			if point == "rollback" {
				if !strings.Contains(e.Error(), "recovery") {
					t.Fatal(e)
				}
				return
			}
			data, err := os.ReadFile(file)
			if err != nil || string(data) != "local" {
				t.Fatal("old content lost", err, string(data))
			}
		})
	}
}
