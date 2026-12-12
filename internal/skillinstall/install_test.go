package skillinstall

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCursorDuplicateDiscovery(t *testing.T) {
	o := Options{Agent: "cursor", Scope: "project", CWD: t.TempDir(), Version: "test", DryRun: true}
	other := filepath.Join(o.CWD, ".agents", "skills", "telnyx-cli")
	if e := os.MkdirAll(other, 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(other, "SKILL.md"), []byte("unmanaged"), 0644); e != nil {
		t.Fatal(e)
	}
	r, e := Install(context.Background(), o)
	if e != nil || len(r.Warnings) != 1 {
		t.Fatal(r, e)
	}
}

func TestManagedCollisionMatrix(t *testing.T) {
	for _, kind := range []string{"unmanaged-identical", "missing-receipt", "corrupt-receipt", "extra-file", "other-source"} {
		t.Run(kind, func(t *testing.T) {
			o := Options{Agent: "codex", Scope: "project", CWD: t.TempDir(), Version: "first"}
			r, e := Install(context.Background(), o)
			if e != nil {
				t.Fatal(e)
			}
			receipt := filepath.Join(r.Target, ".telnyx-install.json")
			switch kind {
			case "unmanaged-identical", "missing-receipt":
				e = os.Remove(receipt)
			case "corrupt-receipt":
				e = os.WriteFile(receipt, []byte("invalid"), 0644)
			case "extra-file":
				e = os.WriteFile(filepath.Join(r.Target, "local.txt"), []byte("keep"), 0644)
			case "other-source":
				var rec Receipt
				data, err := os.ReadFile(receipt)
				if err != nil {
					t.Fatal(err)
				}
				if err = json.Unmarshal(data, &rec); err != nil {
					t.Fatal(err)
				}
				rec.Commit = "0000000000000000000000000000000000000000"
				data, err = json.Marshal(rec)
				if err != nil {
					t.Fatal(err)
				}
				e = os.WriteFile(receipt, data, 0644)
			}
			if e != nil {
				t.Fatal(e)
			}
			o.DryRun = true
			if _, e = Install(context.Background(), o); e == nil {
				t.Fatal("claimed conflicting install")
			}
			o.Force = true
			if r, e = Install(context.Background(), o); e != nil || r.Status != "planned-replace" {
				t.Fatal(r, e)
			}
			o.DryRun = false
			if r, e = Install(context.Background(), o); e != nil || r.Status != "replaced" {
				t.Fatal(r, e)
			}
			if kind == "extra-file" {
				data, e := os.ReadFile(filepath.Join(r.Backup, "local.txt"))
				if e != nil || string(data) != "keep" {
					t.Fatal("extra file not backed up", e)
				}
			}
		})
	}
}

func TestInstallLifecycle(t *testing.T) {
	o := Options{Agent: "codex", Scope: "project", CWD: t.TempDir(), Version: "test", DryRun: true}
	b, e := Embedded()
	if e != nil {
		t.Fatal(e)
	}
	r, e := Install(context.Background(), o)
	if e != nil || r.Status != "planned-install" {
		t.Fatal(r, e)
	}
	entries, _ := os.ReadDir(o.CWD)
	if len(entries) != 0 {
		t.Fatal("dry-run wrote files")
	}
	o.DryRun = false
	r, e = Install(context.Background(), o)
	if e != nil || r.Status != "installed" {
		t.Fatal(r, e)
	}
	path := filepath.Join(r.Target, "SKILL.md")
	data, _ := os.ReadFile(path)
	if !bytes.Equal(data, b.Skill) {
		t.Fatal("bytes differ")
	}
	receiptPath := filepath.Join(r.Target, ".telnyx-install.json")
	receipt, _ := os.ReadFile(receiptPath)
	var doc map[string]any
	if json.Unmarshal(receipt, &doc) != nil || doc["installer"] != "telnyx" {
		t.Fatal(string(receipt))
	}
	before, _ := os.Stat(receiptPath)
	o.Version = "changed"
	r, e = Install(context.Background(), o)
	if e != nil || r.Status != "unchanged" {
		t.Fatal(r, e)
	}
	after, _ := os.Stat(receiptPath)
	if !before.ModTime().Equal(after.ModTime()) {
		t.Fatal("noop wrote receipt")
	}
	if e = os.WriteFile(path, []byte("local"), 0644); e != nil {
		t.Fatal(e)
	}
	if _, e = Install(context.Background(), o); e == nil {
		t.Fatal("overwrote conflict")
	}
	o.Force = true
	r, e = Install(context.Background(), o)
	if e != nil || r.Status != "replaced" {
		t.Fatal(r, e)
	}
	old, e := os.ReadFile(filepath.Join(r.Backup, "SKILL.md"))
	if e != nil || string(old) != "local" {
		t.Fatal(string(old), e)
	}
	physical, _ := filepath.EvalSymlinks(o.CWD)
	rel, _ := filepath.Rel(filepath.Join(physical, ".telnyx-skill-installer", "backups"), r.Backup)
	if !filepath.IsLocal(rel) {
		t.Fatal("backup discoverable", r.Backup)
	}
}
