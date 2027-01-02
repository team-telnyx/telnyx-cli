package cmd

// Handwritten local command: no SDK client, account or network is involved.
import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/team-telnyx/telnyx-cli/internal/skillinstall"
	"github.com/urfave/cli/v3"
	"io"
	"os"
	"strings"
)

func init() { Command.Commands = append(Command.Commands, newSkillsCommand()) }

func newSkillsCommand() *cli.Command {
	return &cli.Command{Name: "skills", Usage: "Install the bundled canonical telnyx-cli agent skill", Category: "TOOLS", Commands: []*cli.Command{{Name: "install", Usage: "Install offline with an explicit agent and scope", Description: "Installs only SKILL.md and its provenance receipt. No account or API key required.\nProject scope means CWD, not Git root. Root response-format flags do not transform\nthis local command; use --json. An invalid TELNYX_BASE_URL is still rejected by\nthe executable before dispatch. --force keeps a backup outside skill discovery roots.\nAgent discovery overlaps: --agent selects a destination, not exclusive visibility.", SkipFlagParsing: true, Flags: []cli.Flag{&cli.StringFlag{Name: "agent", Usage: "Required: claude-code, codex or cursor"}, &cli.StringFlag{Name: "scope", Usage: "Required: project or user"}, &cli.StringFlag{Name: "project-dir", Usage: "Existing project directory (default CWD)"}, &cli.BoolFlag{Name: "force", Usage: "Replace conflicts, retaining a backup"}, &cli.BoolFlag{Name: "dry-run", Usage: "Inspect only; write nothing"}, &cli.BoolFlag{Name: "json", Usage: "Print exactly one structured result"}}, Action: handleSkillsInstall}}}
}

func parseSkills(args []string) (skillinstall.Options, bool, error) {
	var o skillinstall.Options
	var jsonOutput bool
	// Find --json even after an unknown option, so usage failures remain JSON.
	for _, a := range args {
		if a == "--json" || a == "--json=true" {
			jsonOutput = true
		}
	}
	f := flag.NewFlagSet("skills install", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.StringVar(&o.Agent, "agent", "", "")
	f.StringVar(&o.Scope, "scope", "", "")
	f.StringVar(&o.ProjectDir, "project-dir", "", "")
	f.BoolVar(&o.Force, "force", false, "")
	f.BoolVar(&o.DryRun, "dry-run", false, "")
	var ignored bool
	f.BoolVar(&ignored, "json", false, "")
	seen := map[string]bool{}
	for _, a := range args {
		if strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") {
			return o, jsonOutput, fmt.Errorf("use explicit long options, not aliases")
		}
		if strings.HasPrefix(a, "-") {
			name := strings.SplitN(strings.TrimLeft(a, "-"), "=", 2)[0]
			if seen[name] {
				return o, jsonOutput, fmt.Errorf("repeated option --%s", name)
			}
			seen[name] = true
		}
	}
	if e := f.Parse(args); e != nil {
		return o, jsonOutput, e
	}
	if f.NArg() != 0 {
		return o, jsonOutput, fmt.Errorf("positional arguments are not accepted")
	}
	if o.Agent == "" || o.Scope == "" {
		return o, jsonOutput, fmt.Errorf("exactly one --agent and --scope are required")
	}
	if seen["project-dir"] && o.ProjectDir == "" {
		return o, jsonOutput, fmt.Errorf("--project-dir must not be empty")
	}
	return o, jsonOutput, nil
}

func handleSkillsInstall(ctx context.Context, c *cli.Command) error {
	args := c.Args().Slice()
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		return cli.ShowSubcommandHelp(c)
	}
	o, j, e := parseSkills(args)
	r := skillinstall.Result{}
	exit := 2
	if e == nil {
		o.CWD, e = os.Getwd()
		if e == nil && o.Scope == "user" {
			o.Home, e = os.UserHomeDir()
		}
		o.ClaudeConfig = os.Getenv("CLAUDE_CONFIG_DIR")
		o.Version = c.Root().Version
		if o.Version == "" {
			o.Version = "development"
		}
		if e == nil {
			_, e = skillinstall.Resolve(o)
		}
		if e == nil {
			exit = 1
			r, e = skillinstall.Install(ctx, o)
		}
	}
	if e != nil {
		r.Status = "error"
		r.Error = e.Error()
		r.ErrorCode = "install_failed"
		if exit == 2 {
			r.ErrorCode = "invalid_arguments"
		}
	}
	if e == nil {
		r.Hint = map[string]string{"claude-code": "Use /telnyx-cli in Claude Code.", "codex": "Use /skills or $telnyx-cli in Codex.", "cursor": "Open Cursor Skills UI or use /telnyx-cli; restart the agent/session if needed."}[o.Agent]
	}
	out := c.Root().Writer
	if out == nil {
		out = os.Stdout
	}
	if j {
		if err := json.NewEncoder(out).Encode(r); err != nil {
			return cli.Exit(err.Error(), 1)
		}
	} else if e == nil {
		fmt.Fprintf(out, "%s: %s\nSource: %s\n", r.Status, r.Target, r.Commit)
		if r.Backup != "" {
			fmt.Fprintf(out, "Backup: %s\n", r.Backup)
		}
		for _, w := range r.Warnings {
			fmt.Fprintln(out, "Warning:", w)
		}
		fmt.Fprintln(out, r.Hint)
	}
	if e != nil {
		return cli.Exit(e.Error(), exit)
	}
	return nil
}
