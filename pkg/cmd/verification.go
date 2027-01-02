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

var verificationsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the verification identified by ID, including its channel, phone number,\nVerify profile, timeout, and current status.",
	Description: "Returns the verification identified by ID, including its channel, phone number,\nVerify profile, timeout, and current status.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "verification-id",
			Required:  true,
			PathParam: "verification_id",
		},
	},
	Action:          handleVerificationsRetrieve,
	HideHelpCommand: true,
}

var verificationsTriggerCall = cli.Command{
	Name:        "trigger-call",
	Usage:       "Starts a verification for the specified phone number and delivers its code in a\nvoice call using the selected Verify profile. Returns the pending verification\nrecord.",
	Description: "Starts a verification for the specified phone number and delivers its code in a\nvoice call using the selected Verify profile. Returns the pending verification\nrecord.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "phone-number",
			Usage:    "+E164 formatted phone number.",
			Required: true,
			BodyPath: "phone_number",
		},
		&requestflag.Flag[string]{
			Name:     "verify-profile-id",
			Usage:    "The identifier of the associated Verify profile.",
			Required: true,
			BodyPath: "verify_profile_id",
		},
		&requestflag.Flag[*string]{
			Name:     "custom-code",
			Usage:    "Send a self-generated numeric code to the end-user",
			Default:  nil,
			BodyPath: "custom_code",
		},
		&requestflag.Flag[*string]{
			Name:     "extension",
			Usage:    "Optional extension to dial after call is answered using DTMF digits. Valid digits are 0-9, A-D, *, and #. Pauses can be added using w (0.5s) and W (1s).",
			Default:  nil,
			BodyPath: "extension",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-secs",
			Usage:    "The number of seconds the verification code is valid for.",
			BodyPath: "timeout_secs",
		},
	},
	Action:          handleVerificationsTriggerCall,
	HideHelpCommand: true,
}

var verificationsTriggerFlashcall = cli.Command{
	Name:        "trigger-flashcall",
	Usage:       "Starts a verification for the specified phone number and places a brief call\nwith the code embedded in the caller ID. Returns the pending verification\nrecord.",
	Description: "Starts a verification for the specified phone number and places a brief call\nwith the code embedded in the caller ID. Returns the pending verification\nrecord.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "phone-number",
			Usage:    "+E164 formatted phone number.",
			Required: true,
			BodyPath: "phone_number",
		},
		&requestflag.Flag[string]{
			Name:     "verify-profile-id",
			Usage:    "The identifier of the associated Verify profile.",
			Required: true,
			BodyPath: "verify_profile_id",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-secs",
			Usage:    "The number of seconds the verification code is valid for.",
			BodyPath: "timeout_secs",
		},
	},
	Action:          handleVerificationsTriggerFlashcall,
	HideHelpCommand: true,
}

var verificationsTriggerSMS = cli.Command{
	Name:        "trigger-sms",
	Usage:       "Starts a verification for the specified phone number and sends its code by SMS\nusing the selected Verify profile. Returns the pending verification record.",
	Description: "Starts a verification for the specified phone number and sends its code by SMS\nusing the selected Verify profile. Returns the pending verification record.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "phone-number",
			Usage:    "+E164 formatted phone number.",
			Required: true,
			BodyPath: "phone_number",
		},
		&requestflag.Flag[string]{
			Name:     "verify-profile-id",
			Usage:    "The identifier of the associated Verify profile.",
			Required: true,
			BodyPath: "verify_profile_id",
		},
		&requestflag.Flag[*string]{
			Name:     "custom-code",
			Usage:    "Send a self-generated numeric code to the end-user",
			Default:  nil,
			BodyPath: "custom_code",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-secs",
			Usage:    "The number of seconds the verification code is valid for.",
			BodyPath: "timeout_secs",
		},
	},
	Action:          handleVerificationsTriggerSMS,
	HideHelpCommand: true,
}

var verificationsTriggerWhatsappVerification = cli.Command{
	Name:        "trigger-whatsapp-verification",
	Usage:       "Starts a verification for the specified phone number and sends its code over\nWhatsApp using the selected Verify profile. Returns the pending verification\nrecord.",
	Description: "Starts a verification for the specified phone number and sends its code over\nWhatsApp using the selected Verify profile. Returns the pending verification\nrecord.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "phone-number",
			Usage:    "+E164 formatted phone number.",
			Required: true,
			BodyPath: "phone_number",
		},
		&requestflag.Flag[string]{
			Name:     "verify-profile-id",
			Usage:    "The identifier of the associated Verify profile.",
			Required: true,
			BodyPath: "verify_profile_id",
		},
		&requestflag.Flag[*string]{
			Name:     "custom-code",
			Usage:    "Send a self-generated numeric code to the end-user",
			Default:  nil,
			BodyPath: "custom_code",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-secs",
			Usage:    "The number of seconds the verification code is valid for.",
			BodyPath: "timeout_secs",
		},
	},
	Action:          handleVerificationsTriggerWhatsappVerification,
	HideHelpCommand: true,
}

func handleVerificationsRetrieve(ctx context.Context, cmd *cli.Command) error {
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
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Verifications.Get(ctx, cmd.Value("verification-id").(string), options...)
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
		Title:          "verifications retrieve",
		Transform:      transform,
	})
}

func handleVerificationsTriggerCall(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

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

	params := telnyx.VerificationTriggerCallParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Verifications.TriggerCall(ctx, params, options...)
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
		Title:          "verifications trigger-call",
		Transform:      transform,
	})
}

func handleVerificationsTriggerFlashcall(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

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

	params := telnyx.VerificationTriggerFlashcallParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Verifications.TriggerFlashcall(ctx, params, options...)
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
		Title:          "verifications trigger-flashcall",
		Transform:      transform,
	})
}

func handleVerificationsTriggerSMS(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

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

	params := telnyx.VerificationTriggerSMSParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Verifications.TriggerSMS(ctx, params, options...)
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
		Title:          "verifications trigger-sms",
		Transform:      transform,
	})
}

func handleVerificationsTriggerWhatsappVerification(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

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

	params := telnyx.VerificationTriggerWhatsappVerificationParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Verifications.TriggerWhatsappVerification(ctx, params, options...)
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
		Title:          "verifications trigger-whatsapp-verification",
		Transform:      transform,
	})
}
