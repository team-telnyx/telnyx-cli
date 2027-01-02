package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/team-telnyx/telnyx-cli/internal/skillinstall"
	"testing"
)

func TestSkillsArguments(t *testing.T) {
	for _, args := range [][]string{{"--agent", "codex", "--scope", "project", "--scope", "user"}, {"--agent", "codex", "--scope", "project", "--force", "--force"}, {"--agent", "codex", "--scope", "project", "--project-dir="}, {"-agent", "codex", "--scope", "project"}} {
		if _, _, e := parseSkills(args); e == nil {
			t.Fatal("accepted", args)
		}
	}
}

func TestSkillsRealRootAction(t *testing.T) {
	var out bytes.Buffer
	old := Command.Writer
	Command.Writer = &out
	defer func() { Command.Writer = old }()
	if e := Command.Run(context.Background(), []string{"telnyx", "skills", "install", "--agent", "codex", "--scope", "project", "--project-dir", t.TempDir(), "--dry-run", "--json"}); e != nil {
		t.Fatal(e)
	}
	var r skillinstall.Result
	if e := json.Unmarshal(out.Bytes(), &r); e != nil || r.Status != "planned-install" {
		t.Fatal(out.String(), e)
	}
}
