package skillinstall

import (
	"fmt"
	"os"
	"path/filepath"
)

type Options struct {
	Agent, Scope, ProjectDir, CWD, Home, ClaudeConfig, Version string
	Force, DryRun                                              bool
}

type Paths struct{ Base, Target string }

// Resolve resolves only the user-selected base. Descendant symlinks are never
// resolved: the rooted filesystem checks them before inspection and mutation.
func Resolve(o Options) (Paths, error) {
	dirs := map[string]string{"claude-code": ".claude", "codex": ".agents", "cursor": ".cursor"}
	dir, ok := dirs[o.Agent]
	if !ok {
		return Paths{}, fmt.Errorf("--agent must be claude-code, codex or cursor")
	}
	if o.Scope != "user" && o.Scope != "project" {
		return Paths{}, fmt.Errorf("--scope must be project or user")
	}
	base := o.CWD
	if o.Scope == "user" {
		if o.ProjectDir != "" {
			return Paths{}, fmt.Errorf("--project-dir requires project scope")
		}
		base = o.Home
		if base == "" {
			return Paths{}, fmt.Errorf("home directory unavailable")
		}
	} else if o.ProjectDir != "" {
		base = o.ProjectDir
		if !filepath.IsAbs(base) {
			base = filepath.Join(o.CWD, base)
		}
	}
	if base == "" {
		return Paths{}, fmt.Errorf("working directory unavailable")
	}
	abs, err := filepath.Abs(base)
	if err != nil {
		return Paths{}, err
	}
	base, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return Paths{}, err
	}
	info, err := os.Stat(base)
	if err != nil {
		return Paths{}, err
	}
	if !info.IsDir() {
		return Paths{}, fmt.Errorf("base is not a directory")
	}
	target := filepath.Join(base, dir, "skills", "telnyx-cli")
	if o.Agent == "claude-code" && o.Scope == "user" && o.ClaudeConfig != "" {
		if !filepath.IsAbs(o.ClaudeConfig) {
			return Paths{}, fmt.Errorf("CLAUDE_CONFIG_DIR must be absolute")
		}
		// Preserve the physical home anchor when its original spelling is a symlink.
		rel, e := filepath.Rel(abs, o.ClaudeConfig)
		if e == nil && filepath.IsLocal(rel) {
			target = filepath.Join(base, rel, "skills", "telnyx-cli")
		} else {
			target = filepath.Join(o.ClaudeConfig, "skills", "telnyx-cli")
		}
	}
	return Paths{Base: base, Target: target}, nil
}
