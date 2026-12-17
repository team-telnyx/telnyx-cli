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

var messagingHostedNumberOrdersActionsUploadFile = cli.Command{
	Name:        "upload-file",
	Usage:       "Uploads a supporting document to the specified hosted-messaging order.",
	Description: "Uploads a supporting document to the specified hosted-messaging order.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "bill",
			Usage:     "Must be the last month's bill with proof of ownership of all of the numbers in the order in PDF format.",
			BodyPath:  "bill",
			FileInput: true,
		},
		&requestflag.Flag[string]{
			Name:      "loa",
			Usage:     "Must be a signed LOA for the numbers in the order in PDF format.",
			BodyPath:  "loa",
			FileInput: true,
		},
	},
	Action:          handleMessagingHostedNumberOrdersActionsUploadFile,
	HideHelpCommand: true,
}

func handleMessagingHostedNumberOrdersActionsUploadFile(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		MultipartFormEncoded,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.MessagingHostedNumberOrderActionUploadFileParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingHostedNumberOrders.Actions.UploadFile(
		ctx,
		cmd.Value("id").(string),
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
		Title:          "messaging-hosted-number-orders:actions upload-file",
		Transform:      transform,
	})
}
