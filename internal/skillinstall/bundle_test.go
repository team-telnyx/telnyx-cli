package skillinstall

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Exercise Git's checkout conversion even on Unix, where autocrlf is usually off.
func TestBundleSurvivesAutoCRLFCheckout(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("checkout regression requires Git")
	}
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "core.autocrlf=true"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	// Use the shipped attributes, not a test-only approximation of the policy.
	if data, err := os.ReadFile("assets/.gitattributes"); err == nil {
		if err := os.WriteFile(filepath.Join(dir, ".gitattributes"), data, 0644); err != nil {
			t.Fatal(err)
		}
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	original := map[string][]byte{}
	for _, name := range []string{"SKILL.md", "source.json"} {
		data, err := assets.ReadFile("assets/" + name)
		if err != nil {
			t.Fatal(err)
		}
		original[name] = data
		if err := os.WriteFile(filepath.Join(dir, name), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	git("add", ".")
	for name := range original {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	git("checkout", "--", "SKILL.md", "source.json")
	checkedOut := map[string][]byte{}
	for name, want := range original {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		checkedOut[name] = got
		if !bytes.Equal(got, want) {
			t.Errorf("checkout changed exact %s bytes: got %d bytes, want %d", name, len(got), len(want))
		}
	}
	if _, err := ValidateBundle(checkedOut["SKILL.md"], checkedOut["source.json"]); err != nil {
		t.Fatal(err)
	}
}

func TestEmbeddedBundle(t *testing.T) {
	b, err := Embedded()
	if err != nil {
		t.Fatal(err)
	}
	if b.Source.Commit != "0ec21bdc94f4186cdc37c94ddb16fbd521431ce0" {
		t.Fatal(b.Source.Commit)
	}
	for _, tc := range []struct {
		name   string
		mutate func(*Source)
		data   []byte
	}{
		{"schema", func(s *Source) { s.SchemaVersion = 2 }, nil},
		{"commit", func(s *Source) { s.Commit = "main" }, nil},
		{"path", func(s *Source) { s.SourcePath = "../evil" }, nil},
		{"files", func(s *Source) { s.Files["extra"] = "abc" }, nil},
		{"hash", func(s *Source) { s.Files["SKILL.md"] = "bad" }, nil},
		{"frontmatter", func(s *Source) {}, []byte("---\nname: wrong\n---\n")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := b.Source
			s.Files = map[string]string{"SKILL.md": b.Source.Files["SKILL.md"]}
			tc.mutate(&s)
			d := tc.data
			if d == nil {
				d = b.Skill
			}
			m, _ := json.Marshal(s)
			if _, err := ValidateBundle(d, m); err == nil {
				t.Fatal("accepted invalid bundle")
			}
		})
	}
}
