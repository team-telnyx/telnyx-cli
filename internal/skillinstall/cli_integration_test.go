package skillinstall

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCLIIntegration(t *testing.T) {
	repo, e := filepath.Abs(filepath.Join("..", ".."))
	if e != nil {
		t.Fatal(e)
	}
	bin := filepath.Join(t.TempDir(), "telnyx")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	buildCtx, cancelBuild := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancelBuild()
	build := exec.CommandContext(buildCtx, "go", "build", "-o", bin, "./cmd/telnyx")
	build.Dir = repo
	if out, e := build.CombinedOutput(); e != nil {
		t.Fatalf("build: %v\n%s", e, out)
	}
	bundle, e := Embedded()
	if e != nil {
		t.Fatal(e)
	}
	run := func(t *testing.T, project, home string, extraEnv []string, args ...string) (Result, int, string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c := exec.CommandContext(ctx, bin, append([]string{"skills", "install"}, args...)...)
		if runtime.GOOS == "darwin" {
			c = exec.CommandContext(ctx, "/usr/bin/sandbox-exec", append([]string{"-p", "(version 1)(allow default)(deny network*)", bin, "skills", "install"}, args...)...)
		}
		c.Dir = project
		c.Env = []string{"HOME=" + home, "USERPROFILE=" + home, "PATH=" + filepath.Join(home, "no-executables"), "TMPDIR=" + home, "TMP=" + home, "TEMP=" + home, "HTTP_PROXY=http://127.0.0.1:1", "HTTPS_PROXY=http://127.0.0.1:1"}
		if runtime.GOOS == "windows" {
			c.Env = append(c.Env, "SystemRoot="+os.Getenv("SystemRoot"))
		}
		c.Env = append(c.Env, extraEnv...)
		var out, stderr bytes.Buffer
		c.Stdout = &out
		c.Stderr = &stderr
		err := c.Run()
		code := 0
		if err != nil {
			if ex, ok := err.(*exec.ExitError); ok {
				code = ex.ExitCode()
			} else {
				t.Fatal(err)
			}
		}
		if strings.Contains(out.String()+stderr.String(), "sentinel-secret") {
			t.Fatal("credential leaked")
		}
		var r Result
		if out.Len() > 0 {
			d := json.NewDecoder(&out)
			if e := d.Decode(&r); e != nil {
				t.Fatal(e, out.String(), stderr.String())
			}
			if e := d.Decode(new(any)); e != io.EOF {
				t.Fatal("extra stdout document", e)
			}
		}
		return r, code, stderr.String()
	}
	for agent, dir := range map[string]string{"claude-code": ".claude", "codex": ".agents", "cursor": ".cursor"} {
		for _, scope := range []string{"project", "user"} {
			t.Run(agent+"/"+scope, func(t *testing.T) {
				project, home := t.TempDir(), t.TempDir()
				args := []string{"--agent", agent, "--scope", scope, "--json"}
				r, code, err := run(t, project, home, nil, append(args, "--dry-run")...)
				if code != 0 || r.Status != "planned-install" {
					t.Fatal(r, code, err)
				}
				for _, p := range []string{project, home} {
					entries, e := os.ReadDir(p)
					if e != nil || len(entries) != 0 {
						t.Fatal("dry-run wrote", entries, e)
					}
				}
				base := project
				if scope == "user" {
					base = home
				}
				physical, _ := filepath.EvalSymlinks(base)
				target := filepath.Join(physical, dir, "skills", "telnyx-cli")
				r, code, err = run(t, project, home, nil, args...)
				if code != 0 || r.Status != "installed" || r.Target != target {
					t.Fatal(r, code, err)
				}
				data, _ := os.ReadFile(filepath.Join(target, "SKILL.md"))
				if !bytes.Equal(data, bundle.Skill) {
					t.Fatal("canonical bytes differ")
				}
				receipt := filepath.Join(target, ".telnyx-install.json")
				before, _ := os.Stat(receipt)
				r, code, err = run(t, project, home, nil, args...)
				if code != 0 || r.Status != "unchanged" {
					t.Fatal(r, code, err)
				}
				after, _ := os.Stat(receipt)
				if !before.ModTime().Equal(after.ModTime()) {
					t.Fatal("no-op wrote")
				}
			})
		}
	}
	for _, args := range [][]string{{"--json"}, {"--agent", "codex", "--scope", "user", "--project-dir", "x", "--json"}, {"--agent", "codex", "--scope", "project", "--agent", "cursor", "--json"}, {"--agent", "codex", "--scope", "project", "extra", "--json"}, {"--unknown", "--json"}, {"--agent", "codex,cursor", "--scope", "project", "--json"}} {
		t.Run("invalid/"+strings.Join(args, "_"), func(t *testing.T) {
			r, code, err := run(t, t.TempDir(), t.TempDir(), nil, args...)
			if code != 2 || r.Status != "error" || r.ErrorCode != "invalid_arguments" {
				t.Fatal(r, code, err)
			}
		})
	}
	t.Run("base-url", func(t *testing.T) {
		project, home := t.TempDir(), t.TempDir()
		args := []string{"--agent", "codex", "--scope", "project", "--json"}
		r, code, err := run(t, project, home, []string{"TELNYX_BASE_URL=invalid"}, args...)
		if code != 1 || r.Status != "" {
			t.Fatal(r, code, err)
		}
		entries, _ := os.ReadDir(project)
		if len(entries) != 0 {
			t.Fatal(entries)
		}
		r, code, err = run(t, project, home, []string{"TELNYX_BASE_URL=https://example.invalid/v2", "TELNYX_API_KEY=sentinel-secret"}, args...)
		if code != 0 || r.Status != "installed" {
			t.Fatal(r, code, err)
		}
	})
}
