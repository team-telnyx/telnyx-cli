package cmd

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestSkillsRegisteredOnRoot(t *testing.T) {
	counts := map[string]int{}
	for _, c := range Command.Commands {
		counts[c.Name]++
	}
	if counts["skills"] != 1 || counts["email"] != 1 || counts["available-phone-numbers"] != 1 {
		t.Fatal(counts)
	}
	var out bytes.Buffer
	old := Command.Writer
	Command.Writer = &out
	defer func() { Command.Writer = old }()
	if e := Command.Run(context.Background(), []string{"telnyx", "skills", "install", "--help"}); e != nil {
		t.Fatal(e)
	}
	for _, flag := range []string{"--agent", "--scope", "--force", "--dry-run", "--json"} {
		if !strings.Contains(out.String(), flag) {
			t.Fatal(out.String())
		}
	}
}
