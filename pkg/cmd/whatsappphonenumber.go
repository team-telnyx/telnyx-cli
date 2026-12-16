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

var whatsappPhoneNumbersList = cli.Command{
	Name:        "list",
	Usage:       "Retrieve a list of the phone numbers registered for WhatsApp on your account.",
	Description: "Retrieve a list of the phone numbers registered for WhatsApp on your account.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[int64]{
			Name:      "page-number",
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleWhatsappPhoneNumbersList,
	HideHelpCommand: true,
}

var whatsappPhoneNumbersDelete = cli.Command{
	Name:        "delete",
	Usage:       "Removes the specified phone number from Telnyx WhatsApp management.",
	Description: "Removes the specified phone number from Telnyx WhatsApp management.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "phone-number",
			Required:  true,
			PathParam: "phone_number",
		},
	},
	Action:          handleWhatsappPhoneNumbersDelete,
	HideHelpCommand: true,
}

var whatsappPhoneNumbersGet = cli.Command{
	Name:        "get",
	Usage:       "Retrieve a list of the phone numbers registered for WhatsApp on your account.",
	Description: "Retrieve a list of the phone numbers registered for WhatsApp on your account.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[int64]{
			Name:      "page-number",
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			QueryPath: "page[size]",
		},
	},
	Action:          handleWhatsappPhoneNumbersGet,
	HideHelpCommand: true,
}

var whatsappPhoneNumbersResendVerification = cli.Command{
	Name:        "resend-verification",
	Usage:       "Requests a new verification code for the specified WhatsApp phone number.",
	Description: "Requests a new verification code for the specified WhatsApp phone number.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "phone-number",
			Required:  true,
			PathParam: "phone_number",
		},
		&requestflag.Flag[string]{
			Name:     "verification-method",
			Usage:    `Allowed values: "sms", "voice".`,
			Default:  "sms",
			BodyPath: "verification_method",
		},
	},
	Action:          handleWhatsappPhoneNumbersResendVerification,
	HideHelpCommand: true,
}

var whatsappPhoneNumbersRetrieveConversationWindow = cli.Command{
	Name:        "retrieve-conversation-window",
	Usage:       "Returns whether the 24-hour conversation window is currently open for a given\nsource/destination pair. If window_active is false, only template messages may\nbe sent.",
	Description: "Returns whether the 24-hour conversation window is currently open for a given\nsource/destination pair. If window_active is false, only template messages may\nbe sent.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "phone-number",
			Required:  true,
			PathParam: "phone_number",
		},
		&requestflag.Flag[string]{
			Name:      "destination-number",
			Usage:     "Destination phone number in E.164 format",
			Required:  true,
			QueryPath: "destination_number",
		},
	},
	Action:          handleWhatsappPhoneNumbersRetrieveConversationWindow,
	HideHelpCommand: true,
}

var whatsappPhoneNumbersRetrievePhoneNumber = cli.Command{
	Name:        "retrieve-phone-number",
	Usage:       "Returns one WhatsApp phone number linked to the authenticated Telnyx account.\nFor a coexistence number in the `syncing` state, the response includes\n`sync_progress`.",
	Description: "Returns one WhatsApp phone number linked to the authenticated Telnyx account.\nFor a coexistence number in the `syncing` state, the response includes\n`sync_progress`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "phone-number",
			Required:  true,
			PathParam: "phone_number",
		},
	},
	Action:          handleWhatsappPhoneNumbersRetrievePhoneNumber,
	HideHelpCommand: true,
}

var whatsappPhoneNumbersVerify = cli.Command{
	Name:        "verify",
	Usage:       "Submits the verification code received for the specified WhatsApp phone number.",
	Description: "Submits the verification code received for the specified WhatsApp phone number.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "phone-number",
			Required:  true,
			PathParam: "phone_number",
		},
		&requestflag.Flag[string]{
			Name:     "code",
			Required: true,
			BodyPath: "code",
		},
	},
	Action:          handleWhatsappPhoneNumbersVerify,
	HideHelpCommand: true,
}

func handleWhatsappPhoneNumbersList(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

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

	params := telnyx.WhatsappPhoneNumberListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Whatsapp.PhoneNumbers.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "whatsapp:phone-numbers list",
			Transform:      transform,
		})
	} else {
		iter := client.Whatsapp.PhoneNumbers.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "whatsapp:phone-numbers list",
			Transform:      transform,
		})
	}
}

func handleWhatsappPhoneNumbersDelete(ctx context.Context, cmd *cli.Command) error {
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
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	return client.Whatsapp.PhoneNumbers.Delete(ctx, cmd.Value("phone-number").(string), options...)
}

func handleWhatsappPhoneNumbersGet(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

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

	params := telnyx.WhatsappPhoneNumberGetParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Whatsapp.PhoneNumbers.Get(ctx, params, options...)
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
		Title:          "whatsapp:phone-numbers get",
		Transform:      transform,
	})
}

func handleWhatsappPhoneNumbersResendVerification(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.WhatsappPhoneNumberResendVerificationParams{}

	return client.Whatsapp.PhoneNumbers.ResendVerification(
		ctx,
		cmd.Value("phone-number").(string),
		params,
		options...,
	)
}

func handleWhatsappPhoneNumbersRetrieveConversationWindow(ctx context.Context, cmd *cli.Command) error {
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
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.WhatsappPhoneNumberGetConversationWindowParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Whatsapp.PhoneNumbers.GetConversationWindow(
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
		Title:          "whatsapp:phone-numbers retrieve-conversation-window",
		Transform:      transform,
	})
}

func handleWhatsappPhoneNumbersRetrievePhoneNumber(ctx context.Context, cmd *cli.Command) error {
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
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Whatsapp.PhoneNumbers.GetPhoneNumber(ctx, cmd.Value("phone-number").(string), options...)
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
		Title:          "whatsapp:phone-numbers retrieve-phone-number",
		Transform:      transform,
	})
}

func handleWhatsappPhoneNumbersVerify(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.WhatsappPhoneNumberVerifyParams{}

	return client.Whatsapp.PhoneNumbers.Verify(
		ctx,
		cmd.Value("phone-number").(string),
		params,
		options...,
	)
}
