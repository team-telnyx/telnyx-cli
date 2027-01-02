// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/team-telnyx/telnyx-cli/internal/apiquery"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
	"github.com/team-telnyx/telnyx-go/v4"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var aiSandboxesExecsCreate = cli.Command{
	Name:        "create",
	Usage:       "Starts a command inside a running sandbox and returns the exec at once:\n`running`, or `exited` with its `exit_code` if it already finished. It doesn't\nwait for the command or stream its output: attach to the exec's WebSocket for\nits output and stdin, or wait for the exit code with\n`GET /ai/sandboxes/{sandbox_id}/execs/{exec_id}?wait=…`.",
	Description: "Starts a command inside a running sandbox and returns the exec at once:\n`running`, or `exited` with its `exit_code` if it already finished. It doesn't\nwait for the command or stream its output: attach to the exec's WebSocket for\nits output and stdin, or wait for the exit code with\n`GET /ai/sandboxes/{sandbox_id}/execs/{exec_id}?wait=…`.\n\nIf the sandbox can't confirm the start within a few seconds (it may still be\nstarting up), the exec comes back `starting`, and the start completes in the\nbackground: follow it with `GET /ai/sandboxes/{sandbox_id}/execs/{exec_id}`. A\nstart that can't be confirmed within 5 minutes ends `failed` with reason\n`agent_unavailable`.\n\nThe process keeps running when you disconnect. It uses the sandbox's working\ndirectory and environment unless you override them.\n\nSend an `Idempotency-Key`: a retry with the same key returns the same exec\ninstead of starting the command twice, and completes a start that was still\n`starting`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sandbox-id",
			Required:  true,
			PathParam: "sandbox_id",
		},
		&requestflag.Flag[[]string]{
			Name:     "command",
			Usage:    "Argv to run, e.g. `[\"python\", \"train.py\"]`: at most 4096 arguments, each at most 131071 bytes in UTF-8, at most 1 MiB in total, with no NUL byte (else `invalid_command`).",
			Required: true,
			BodyPath: "command",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "env",
			Usage:    "Extra environment variables on top of the sandbox's environment. Same rules as on create: POSIX names, no `TELNYX_SANDBOX_` prefix, size limits (else `invalid_env`).",
			BodyPath: "env",
		},
		&requestflag.Flag[*int64]{
			Name:     "timeout",
			Usage:    "Stop the process after this many seconds (status `terminated`, reason `timeout`). Default: no limit. At most 2147483647 (about 68 years); it never outlives the sandbox.",
			BodyPath: "timeout",
		},
		&requestflag.Flag[*string]{
			Name:     "workdir",
			Usage:    "Absolute working directory (else `invalid_workdir`). Defaults to the sandbox's working directory.",
			BodyPath: "workdir",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAISandboxesExecsCreate,
	HideHelpCommand: true,
}

var aiSandboxesExecsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the exec: `status`, `exit_code` and `reason`. With `wait`, it's a\nlong-poll: it returns as soon as the exec has ended, or after at most 10 s,\nalways with `200`; call again until `status` is `exited`, `failed` or\n`terminated`. If the sandbox can't answer, you get the last known state.",
	Description: "Returns the exec: `status`, `exit_code` and `reason`. With `wait`, it's a\nlong-poll: it returns as soon as the exec has ended, or after at most 10 s,\nalways with `200`; call again until `status` is `exited`, `failed` or\n`terminated`. If the sandbox can't answer, you get the last known state.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sandbox-id",
			Required:  true,
			PathParam: "sandbox_id",
		},
		&requestflag.Flag[string]{
			Name:      "exec-id",
			Required:  true,
			PathParam: "exec_id",
		},
		&requestflag.Flag[int64]{
			Name:      "wait",
			Usage:     "Seconds to wait for the exec to end. `0` (default) returns at once; the server waits at most 10 s and clamps larger values.",
			Default:   0,
			QueryPath: "wait",
		},
	},
	Action:          handleAISandboxesExecsRetrieve,
	HideHelpCommand: true,
}

var aiSandboxesExecsList = cli.Command{
	Name:        "list",
	Usage:       "Lists the sandbox's execs, newest first, optionally filtered by `status`. Works\non terminated sandboxes too, while they're readable. A status here may lag the\nprocess by up to about 15 s; `GET /ai/sandboxes/{sandbox_id}/execs/{exec_id}`\nasks the sandbox.",
	Description: "Lists the sandbox's execs, newest first, optionally filtered by `status`. Works\non terminated sandboxes too, while they're readable. A status here may lag the\nprocess by up to about 15 s; `GET /ai/sandboxes/{sandbox_id}/execs/{exec_id}`\nasks the sandbox.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sandbox-id",
			Required:  true,
			PathParam: "sandbox_id",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "Page number (1-based).",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "Number of items per page (max 100).",
			Default:   20,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[[]string]{
			Name:      "status",
			Usage:     "One or more statuses (repeat the parameter).",
			QueryPath: "status",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleAISandboxesExecsList,
	HideHelpCommand: true,
}

var aiSandboxesExecsKill = cli.Command{
	Name:        "kill",
	Usage:       "Sends a signal to the exec's process group (default `SIGKILL`). It's\nasynchronous: the response shows the exec as it is right after; with `SIGKILL`\nit ends shortly after with `status` `exited` and `exit_code` 137 (128 + the\nsignal number). Signalling an exec that already ended changes nothing.",
	Description: "Sends a signal to the exec's process group (default `SIGKILL`). It's\nasynchronous: the response shows the exec as it is right after; with `SIGKILL`\nit ends shortly after with `status` `exited` and `exit_code` 137 (128 + the\nsignal number). Signalling an exec that already ended changes nothing.\n\nAn exec still `starting` can only be cancelled: `SIGKILL` makes sure the command\nnever runs (it ends `failed` with reason `cancelled`); another signal gets\n`exec_not_started`. Retry once it's `running`.\n\nWith an `Idempotency-Key`, a retry replays the first answer. Two overlapping\nrequests with the same key may both deliver the signal.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sandbox-id",
			Required:  true,
			PathParam: "sandbox_id",
		},
		&requestflag.Flag[string]{
			Name:      "exec-id",
			Required:  true,
			PathParam: "exec_id",
		},
		&requestflag.Flag[string]{
			Name:     "signal",
			Usage:    "Default `SIGKILL`.",
			Default:  "SIGKILL",
			BodyPath: "signal",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAISandboxesExecsKill,
	HideHelpCommand: true,
}

func handleAISandboxesExecsCreate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("sandbox-id") && len(unusedArgs) > 0 {
		cmd.Set("sandbox-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.AISandboxExecNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Sandboxes.Execs.New(
		ctx,
		cmd.Value("sandbox-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "ai:sandboxes:execs create",
		Transform:      transform,
	})
}

func handleAISandboxesExecsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("exec-id") && len(unusedArgs) > 0 {
		cmd.Set("exec-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.AISandboxExecGetParams{
		SandboxID: cmd.Value("sandbox-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Sandboxes.Execs.Get(
		ctx,
		cmd.Value("exec-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "ai:sandboxes:execs retrieve",
		Transform:      transform,
	})
}

func handleAISandboxesExecsList(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("sandbox-id") && len(unusedArgs) > 0 {
		cmd.Set("sandbox-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.AISandboxExecListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.AI.Sandboxes.Execs.List(
			ctx,
			cmd.Value("sandbox-id").(string),
			params,
			options...,
		)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:sandboxes:execs list",
			Transform:      transform,
		})
	} else {
		iter := client.AI.Sandboxes.Execs.ListAutoPaging(
			ctx,
			cmd.Value("sandbox-id").(string),
			params,
			options...,
		)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:sandboxes:execs list",
			Transform:      transform,
		})
	}
}

func handleAISandboxesExecsKill(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("exec-id") && len(unusedArgs) > 0 {
		cmd.Set("exec-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.AISandboxExecKillParams{
		SandboxID: cmd.Value("sandbox-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Sandboxes.Execs.Kill(
		ctx,
		cmd.Value("exec-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "ai:sandboxes:execs kill",
		Transform:      transform,
	})
}
