# Install the Telnyx CLI skill

> Development snapshot: the currently embedded canonical commit is
> `0ec21bdc94f4186cdc37c94ddb16fbd521431ce0`. Its known stale CLI examples
> require a separate canonical-content review and approved repin before release.
> Snapshot integrity is not content-quality or release approval.

```sh
telnyx skills install --agent claude-code --scope project
telnyx skills install --agent codex --scope user
telnyx skills install --agent cursor --scope project --project-dir /path/to/project
telnyx skills install --agent codex --scope project --dry-run --json
```

This local command installs only the bundled `telnyx-cli` skill. It needs no
account, API key, network, Node, npm, Git or assistant executable. It does not
modify agent settings, credentials, hooks, MCP, plugins, shell profiles,
`AGENTS.md` or `CLAUDE.md`, invoke a model, or approve assistant permissions.
The executable still rejects an invalid `TELNYX_BASE_URL` before dispatch,
even for this local command, without installing anything.

## Explicit destinations

Exactly one `--agent` and `--scope` are required. No aliases, repeated options,
agent lists or positional arguments are accepted. Project scope means the current
working directory, **not** the Git root. `--project-dir` selects an existing
absolute or CWD-relative directory and is not accepted with user scope. The
selected base is resolved to its physical path once. The command does not expand
literal `~` or environment variable strings (your shell may expand them first).

| Agent | Project scope | User scope |
| --- | --- | --- |
| `claude-code` | `.claude/skills/telnyx-cli` | `$HOME/.claude/skills/telnyx-cli` |
| `codex` | `.agents/skills/telnyx-cli` | `$HOME/.agents/skills/telnyx-cli` |
| `cursor` | `.cursor/skills/telnyx-cli` | `$HOME/.cursor/skills/telnyx-cli` |

Home is determined by the operating system (`os.UserHomeDir`, including
`USERPROFILE` on Windows). A nonempty absolute `CLAUDE_CONFIG_DIR` overrides
Claude's user configuration root; relative values are rejected. `CODEX_HOME`
does not change Codex skill placement.

Each target contains the exact canonical `SKILL.md` and `.telnyx-install.json`.
The receipt records schema version, repository, immutable commit, source path,
SHA-256, installer, CLI version, agent and scope. It contains no installation
timestamp, absolute user path or credentials. This is provenance and integrity,
not a cryptographic signature.

## Conflicts, dry-run and output

`--dry-run` validates the bundle and inspects the target without creating parents,
locks, staging files, receipts or backups. It reports `planned-install` or
`planned-replace` (the latter requires `--force`), or a conflict. It does not
promise that a future write will succeed.

An exact managed install returns `unchanged`, preserving its original receipt and
CLI version without writes. Missing/corrupt receipts, local edits, extra files,
changed source or unmanaged folders are conflicts, even if an unmanaged
`SKILL.md` happens to match. `--force` permits replacement of a regular directory
and retains the entire old directory as a backup; it never overrides unsafe
paths or recovery locks. Symlinks and special files are refused.

`--json` emits one result on stdout, with diagnostics on stderr. Root API response
format flags do not transform this command. Results include status, target and
source commit, plus backup, warnings and discovery hint when applicable. Errors
use `status: error` with `error_code` and `error`. Exit codes are 0 for success or
successful dry-run, 2 for invalid arguments and 1 for installation failures.
Pre-dispatch executable errors, including invalid `TELNYX_BASE_URL`, retain the
existing executable's stderr-only behavior.

## Discovery is not exclusive

- Claude Code: `/telnyx-cli`.
- Codex: `/skills` or `$telnyx-cli`.
- Cursor: Skills UI or `/telnyx-cli`; restart the agent/session if needed.

`--agent` selects a destination, not exclusive visibility. Cursor can also scan
`.agents`, `.claude` and legacy `.codex` skill roots. The installer warns about
same-named skills there at the selected scope and leaves them untouched. This is
not a complete search of ancestor, nested or plugin scopes. Actual assistant UI
behavior is not tested by installing files alone.

## Backups and recovery

State lives in `<base>/.telnyx-skill-installer/` (private mode 0700 on Unix).
For user scope, base remains the physical home even with a Claude config override.
Backups are at `backups/<unique-id>/telnyx-cli`, **outside** scanned skills roots.
Keep them until you explicitly decide to delete them. No uninstall or automatic
update command is provided.

A sibling `.telnyx-cli.install.lock` protects the destination. A transaction
journal records target, stage and backup paths before the old directory moves.
The installer stages, flushes and verifies files, renames directories, then reads
back the published files. Ordinary failures attempt rollback. A failed rollback
retains recovery metadata and reports paths. This is a recoverable transaction,
not an atomic two-directory swap or a race-proof hostile-process sandbox.
State and target must support hardlinks on the same filesystem; otherwise the
installer fails before moving the old target. It never falls back to copying
through user links or overwriting files in place.

If a lock or journal remains:

1. Stop other installation attempts and confirm no installer is still running.
2. Inspect the reported lock and journal, and preserve copies of every referenced
   tree. Do not execute journal content or blindly delete metadata.
3. Determine whether target holds the original, new, or incomplete installation.
   Compare `SKILL.md` and the receipt hashes; inspect the retained backup.
4. If restoring a backup, first move any existing target to a separately chosen
   safe location outside skill roots. Move the verified backup to the exact
   target only when the target is absent; never overwrite another backup.
5. After verifying the chosen target and preserving anything needed, explicitly
   remove only the stale journal/lock and identified abandoned stage. Retry a
   dry-run. `--force` deliberately does not automate recovery.

## Maintainers and release gates

Update the snapshot only after separately reviewing canonical content:

```sh
go run ./internal/skillinstall/cmd/sync --commit <full-reviewed-40-hex-commit>
go run ./internal/skillinstall/cmd/sync --commit <same-commit> --check
```

The maintainer-only tool reads the fixed public GitHub repository, bounds
responses, rejects redirects and extra files/links/submodules, and validates
before writing assets. It is not part of runtime installation. Never substitute
`main` or rewrite downloaded skill bytes locally.

Native Linux/macOS/Windows CI runs the installer and real-root command tests;
cross-compilation alone is not Windows filesystem acceptance. Local macOS smoke
tests deny network with the OS sandbox; proxy settings elsewhere are not an OS
network-isolation guarantee. Release still requires approved canonical examples,
SDK-config preservation, fresh pinned regeneration and normalization twice,
attested promotion with the matching Go SDK, exact release-head checks, and
separately approved publication plus downloaded-binary smoke tests. Local source
checks do not establish any of those external gates.
