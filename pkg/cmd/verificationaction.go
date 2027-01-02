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

var verificationsActionsVerify = cli.Command{
	Name:        "verify",
	Usage:       "Checks the supplied code, or the supplied status for a custom-code verification,\nagainst the verification identified by ID. The response indicates whether the\nverification was accepted or rejected.",
	Description: "Checks the supplied code, or the supplied status for a custom-code verification,\nagainst the verification identified by ID. The response indicates whether the\nverification was accepted or rejected.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "verification-id",
			Required:  true,
			PathParam: "verification_id",
		},
		&requestflag.Flag[string]{
			Name:     "code",
			Usage:    "This is the code the user submits for verification.",
			BodyPath: "code",
		},
		&requestflag.Flag[string]{
			Name:     "status",
			Usage:    "Identifies if the verification code has been accepted or rejected. Only permitted if custom_code was used for the verification.",
			BodyPath: "status",
		},
	},
	Action:          handleVerificationsActionsVerify,
	HideHelpCommand: true,
}

func handleVerificationsActionsVerify(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("verification-id") && len(unusedArgs) > 0 {
		cmd.Set("verification-id", unusedArgs[0])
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

	params := telnyx.VerificationActionVerifyParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Verifications.Actions.Verify(
		ctx,
		cmd.Value("verification-id").(string),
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
		Title:          "verifications:actions verify",
		Transform:      transform,
	})
}
