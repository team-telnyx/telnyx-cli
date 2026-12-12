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

var texmlAccountsCallsRecordingsRecordingSidJson = cli.Command{
	Name:        "recording-sid-json",
	Usage:       "Updates recording resource for particular call.",
	Description: "Updates recording resource for particular call.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "account-sid",
			Required:  true,
			PathParam: "account_sid",
		},
		&requestflag.Flag[string]{
			Name:      "call-sid",
			Required:  true,
			PathParam: "call_sid",
		},
		&requestflag.Flag[string]{
			Name:      "recording-sid",
			Required:  true,
			PathParam: "recording_sid",
		},
		&requestflag.Flag[string]{
			Name:     "status",
			Usage:    `Allowed values: "in-progress", "paused", "stopped".`,
			BodyPath: "Status",
		},
	},
	Action:          handleTexmlAccountsCallsRecordingsRecordingSidJson,
	HideHelpCommand: true,
}

func handleTexmlAccountsCallsRecordingsRecordingSidJson(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("recording-sid") && len(unusedArgs) > 0 {
		cmd.Set("recording-sid", unusedArgs[0])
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

	params := telnyx.TexmlAccountCallRecordingRecordingSidJsonParams{
		AccountSid: cmd.Value("account-sid").(string),
		CallSid:    cmd.Value("call-sid").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Texml.Accounts.Calls.Recordings.RecordingSidJson(
		ctx,
		cmd.Value("recording-sid").(string),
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
		Title:          "texml:accounts:calls:recordings recording-sid-json",
		Transform:      transform,
	})
}
