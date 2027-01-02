package skillinstall

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolve(t *testing.T) {
	base := t.TempDir()
	physical, err := filepath.EvalSymlinks(base)
	if err != nil {
		t.Fatal(err)
	}
	for agent, dir := range map[string]string{"claude-code": ".claude", "codex": ".agents", "cursor": ".cursor"} {
		for _, scope := range []string{"user", "project"} {
			t.Run(agent+scope, func(t *testing.T) {
				p, e := Resolve(Options{Agent: agent, Scope: scope, CWD: base, Home: base})
				if e != nil {
					t.Fatal(e)
				}
				want := filepath.Join(physical, dir, "skills", "telnyx-cli")
				if p.Target != want {
					t.Fatalf("%s != %s", p.Target, want)
				}
			})
		}
	}
	for _, o := range []Options{{Agent: "other", Scope: "project", CWD: base}, {Agent: "codex", Scope: "bad", CWD: base}, {Agent: "codex", Scope: "user", Home: base, ProjectDir: base}, {Agent: "codex", Scope: "user"}, {Agent: "claude-code", Scope: "user", Home: base, ClaudeConfig: "relative"}, {Agent: "codex", Scope: "project", CWD: base, ProjectDir: "missing"}} {
		if _, e := Resolve(o); e == nil {
			t.Fatalf("accepted %+v", o)
		}
	}
	custom := filepath.Join(base, "custom config")
	p, e := Resolve(Options{Agent: "claude-code", Scope: "user", Home: base, ClaudeConfig: custom})
	if e != nil || p.Target != filepath.Join(physical, "custom config", "skills", "telnyx-cli") {
		t.Fatal(p, e)
	}
	project := filepath.Join(base, "space 日本")
	if e := os.Mkdir(project, 0755); e != nil {
		t.Fatal(e)
	}
	p, e = Resolve(Options{Agent: "codex", Scope: "project", CWD: base, ProjectDir: "space 日本"})
	if e != nil || p.Base != filepath.Join(physical, "space 日本") {
		t.Fatal(p, e)
	}
}
