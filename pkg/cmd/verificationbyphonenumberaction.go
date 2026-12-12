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

var verificationsByPhoneNumberActionsVerify = cli.Command{
	Name:        "verify",
	Usage:       "Submits a verification code for the specified phone number and Verify profile.\nThe response indicates whether the code was accepted or rejected.",
	Description: "Submits a verification code for the specified phone number and Verify profile.\nThe response indicates whether the code was accepted or rejected.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "phone-number",
			Usage:     "+E164 formatted phone number.",
			Required:  true,
			PathParam: "phone_number",
		},
		&requestflag.Flag[string]{
			Name:     "code",
			Usage:    "This is the code the user submits for verification.",
			Required: true,
			BodyPath: "code",
		},
		&requestflag.Flag[string]{
			Name:     "verify-profile-id",
			Usage:    "The identifier of the associated Verify profile.",
			Required: true,
			BodyPath: "verify_profile_id",
		},
	},
	Action:          handleVerificationsByPhoneNumberActionsVerify,
	HideHelpCommand: true,
}

func handleVerificationsByPhoneNumberActionsVerify(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("phone-number") && len(unusedArgs) > 0 {
		cmd.Set("phone-number", unusedArgs[0])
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

	params := telnyx.VerificationByPhoneNumberActionVerifyParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Verifications.ByPhoneNumber.Actions.Verify(
		ctx,
		cmd.Value("phone-number").(string),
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
		Title:          "verifications:by-phone-number:actions verify",
		Transform:      transform,
	})
}
