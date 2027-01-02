package skillinstall

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

type Result struct {
	Status    string   `json:"status"`
	Target    string   `json:"target,omitempty"`
	Commit    string   `json:"commit,omitempty"`
	Backup    string   `json:"backup,omitempty"`
	Warnings  []string `json:"warnings,omitempty"`
	Hint      string   `json:"hint,omitempty"`
	ErrorCode string   `json:"error_code,omitempty"`
	Error     string   `json:"error,omitempty"`
}

type Receipt struct {
	Source
	Installer  string `json:"installer"`
	CLIVersion string `json:"cli_version"`
	Agent      string `json:"agent"`
	Scope      string `json:"scope"`
}

func Install(ctx context.Context, o Options) (Result, error) { return install(ctx, o, nil) }

func install(ctx context.Context, o Options, hook func(string) error) (Result, error) {
	b, e := Embedded()
	if e != nil {
		return Result{}, e
	}
	p, e := Resolve(o)
	if e != nil {
		return Result{}, e
	}
	r := Result{Target: p.Target, Commit: b.Source.Commit}
	d, e := openDisk(p, hook)
	if e != nil {
		return r, e
	}
	defer d.root.Close()
	if o.Agent == "cursor" {
		for _, dir := range []string{".agents", ".claude", ".codex"} {
			path := filepath.Join(d.base, dir, "skills", "telnyx-cli")
			if e := d.safePath(path); e != nil {
				r.Warnings = append(r.Warnings, fmt.Sprintf("Cannot safely inspect %s; discovery may overlap", filepath.Join(d.root.Name(), path)))
				continue
			}
			if _, e := d.root.Lstat(path); e == nil {
				r.Warnings = append(r.Warnings, fmt.Sprintf("Cursor may also discover %s; left unchanged (other ancestor, nested and plugin scopes are not searched)", filepath.Join(d.root.Name(), path)))
			} else if !os.IsNotExist(e) {
				r.Warnings = append(r.Warnings, fmt.Sprintf("Cannot inspect %s: %v", path, e))
			}
		}
	}
	if e = d.markers(); e != nil {
		return r, e
	}
	status, e := inspect(d.root, d.target, b, o)
	if e != nil {
		return r, e
	}
	if status == "unchanged" {
		r.Status = status
		return r, nil
	}
	if o.DryRun {
		r.Status = "planned-" + status
		return r, nil
	}
	if e = ctx.Err(); e != nil {
		return r, e
	}
	r.Backup, e = d.publish(ctx, b, o, status)
	if e != nil {
		return r, e
	}
	if status == "replace" {
		r.Status = "replaced"
	} else {
		r.Status = "installed"
	}
	return r, nil
}

func inspect(root *os.Root, target string, b Bundle, o Options) (string, error) {
	info, e := root.Lstat(target)
	if os.IsNotExist(e) {
		return "install", nil
	}
	if e != nil {
		return "", e
	}
	if !info.IsDir() {
		return "", fmt.Errorf("unsafe target: %s", target)
	}
	if e := (&disk{root: root}).safeTree(target); e != nil {
		return "", e
	}
	entries, e := fs.ReadDir(root.FS(), filepath.ToSlash(target))
	if e != nil {
		return "", e
	}
	data, e1 := root.ReadFile(filepath.Join(target, "SKILL.md"))
	rec, e2 := root.ReadFile(filepath.Join(target, ".telnyx-install.json"))
	var r Receipt
	if len(entries) == 2 && e1 == nil && e2 == nil && decodeJSON(rec, &r) == nil && r.Installer == "telnyx" && r.Agent == o.Agent && r.Scope == o.Scope && r.CLIVersion != "" && bytes.Equal(data, b.Skill) {
		source, _ := json.Marshal(r.Source)
		if _, e := ValidateBundle(data, source); e == nil && r.Commit == b.Source.Commit {
			return "unchanged", nil
		}
	}
	if !o.Force {
		return "", fmt.Errorf("conflict at %s; use --force to retain a backup and replace", target)
	}
	return "replace", nil
}
