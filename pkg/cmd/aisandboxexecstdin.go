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

var aiSandboxesExecsStdinClose = cli.Command{
	Name:        "close",
	Usage:       "Sends EOF to the exec's stdin, as the exec attach WebSocket's `stdin_eof`\nmessage does: the process sees it once the input already accepted has been\nwritten. Disconnecting never sends EOF; a process reading stdin keeps waiting\nuntil you call this. Closing it twice, or on an exec that ended, changes\nnothing.",
	Description: "Sends EOF to the exec's stdin, as the exec attach WebSocket's `stdin_eof`\nmessage does: the process sees it once the input already accepted has been\nwritten. Disconnecting never sends EOF; a process reading stdin keeps waiting\nuntil you call this. Closing it twice, or on an exec that ended, changes\nnothing.\n\nAn exec still `starting` is started first. While your organization's sandboxes\nare disabled, that's refused with `sandboxes_disabled`.",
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
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAISandboxesExecsStdinClose,
	HideHelpCommand: true,
}

func handleAISandboxesExecsStdinClose(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AISandboxExecStdinCloseParams{
		SandboxID: cmd.Value("sandbox-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Sandboxes.Execs.Stdin.Close(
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
		Title:          "ai:sandboxes:execs:stdin close",
		Transform:      transform,
	})
}
