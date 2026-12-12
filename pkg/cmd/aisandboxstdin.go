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

var aiSandboxesStdinClose = cli.Command{
	Name:        "close",
	Usage:       "Sends EOF to the stdin of the sandbox's main process, as the attach WebSocket's\n`stdin_eof` message does: the process sees it once the input already accepted\nhas been written. Disconnecting from the attach WebSocket never sends EOF.\nClosing it twice changes nothing.",
	Description: "Sends EOF to the stdin of the sandbox's main process, as the attach WebSocket's\n`stdin_eof` message does: the process sees it once the input already accepted\nhas been written. Disconnecting from the attach WebSocket never sends EOF.\nClosing it twice changes nothing.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sandbox-id",
			Required:  true,
			PathParam: "sandbox_id",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAISandboxesStdinClose,
	HideHelpCommand: true,
}

func handleAISandboxesStdinClose(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AISandboxStdinCloseParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Sandboxes.Stdin.Close(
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
		Title:          "ai:sandboxes:stdin close",
		Transform:      transform,
	})
}
