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

var messagingHostedNumberOrdersCreate = cli.Command{
	Name:        "create",
	Usage:       "Creates an order to enable Telnyx messaging on phone numbers whose voice service\nremains with another carrier.",
	Description: "Creates an order to enable Telnyx messaging on phone numbers whose voice service\nremains with another carrier.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "messaging-profile-id",
			Usage:    "Automatically associate the number with this messaging profile ID when the order is complete.",
			BodyPath: "messaging_profile_id",
		},
		&requestflag.Flag[[]string]{
			Name:     "phone-number",
			Usage:    "Phone numbers to be used for hosted messaging.",
			BodyPath: "phone_numbers",
		},
	},
	Action:          handleMessagingHostedNumberOrdersCreate,
	HideHelpCommand: true,
}

var messagingHostedNumberOrdersRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the current state, phone numbers, and required actions for the specified\nhosted-messaging order.",
	Description: "Returns the current state, phone numbers, and required actions for the specified\nhosted-messaging order.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleMessagingHostedNumberOrdersRetrieve,
	HideHelpCommand: true,
}

var messagingHostedNumberOrdersList = cli.Command{
	Name:        "list",
	Usage:       "Returns hosted-messaging orders for the authenticated account. Apply the\ndocumented filters and pagination parameters to narrow the result set.",
	Description: "Returns hosted-messaging orders for the authenticated account. Apply the\ndocumented filters and pagination parameters to narrow the result set.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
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
	Action:          handleMessagingHostedNumberOrdersList,
	HideHelpCommand: true,
}

var messagingHostedNumberOrdersDelete = cli.Command{
	Name:        "delete",
	Usage:       "Delete a messaging hosted number order and all associated phone numbers.",
	Description: "Delete a messaging hosted number order and all associated phone numbers.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleMessagingHostedNumberOrdersDelete,
	HideHelpCommand: true,
}

var messagingHostedNumberOrdersCheckEligibility = cli.Command{
	Name:        "check-eligibility",
	Usage:       "Checks whether the supplied phone numbers are eligible for hosted messaging\nbefore an order is created.",
	Description: "Checks whether the supplied phone numbers are eligible for hosted messaging\nbefore an order is created.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]string]{
			Name:     "phone-number",
			Usage:    "List of phone numbers to check eligibility",
			Required: true,
			BodyPath: "phone_numbers",
		},
	},
	Action:          handleMessagingHostedNumberOrdersCheckEligibility,
	HideHelpCommand: true,
}

var messagingHostedNumberOrdersCreateVerificationCodes = cli.Command{
	Name:        "create-verification-codes",
	Usage:       "Create verification codes to validate numbers of the hosted order. The\nverification codes will be sent to the numbers of the hosted order.",
	Description: "Create verification codes to validate numbers of the hosted order. The\nverification codes will be sent to the numbers of the hosted order.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]string]{
			Name:     "phone-number",
			Required: true,
			BodyPath: "phone_numbers",
		},
		&requestflag.Flag[string]{
			Name:     "verification-method",
			Usage:    `Allowed values: "sms", "call".`,
			Required: true,
			BodyPath: "verification_method",
		},
	},
	Action:          handleMessagingHostedNumberOrdersCreateVerificationCodes,
	HideHelpCommand: true,
}

var messagingHostedNumberOrdersValidateCodes = requestflag.WithInnerFlags(cli.Command{
	Name:        "validate-codes",
	Usage:       "Validate the verification codes sent to the numbers of the hosted order. The\nverification codes must be created in the verification codes endpoint.",
	Description: "Validate the verification codes sent to the numbers of the hosted order. The\nverification codes must be created in the verification codes endpoint.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "verification-code",
			Required: true,
			BodyPath: "verification_codes",
		},
	},
	Action:          handleMessagingHostedNumberOrdersValidateCodes,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"verification-code": {
		&requestflag.InnerFlag[string]{
			Name:       "verification-code.code",
			InnerField: "code",
		},
		&requestflag.InnerFlag[string]{
			Name:       "verification-code.phone-number",
			InnerField: "phone_number",
		},
	},
})

func handleMessagingHostedNumberOrdersCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MessagingHostedNumberOrderNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingHostedNumberOrders.New(ctx, params, options...)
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
		Title:          "messaging-hosted-number-orders create",
		Transform:      transform,
	})
}

func handleMessagingHostedNumberOrdersRetrieve(ctx context.Context, cmd *cli.Command) error {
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
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingHostedNumberOrders.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "messaging-hosted-number-orders retrieve",
		Transform:      transform,
	})
}

func handleMessagingHostedNumberOrdersList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MessagingHostedNumberOrderListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.MessagingHostedNumberOrders.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-hosted-number-orders list",
			Transform:      transform,
		})
	} else {
		iter := client.MessagingHostedNumberOrders.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-hosted-number-orders list",
			Transform:      transform,
		})
	}
}

func handleMessagingHostedNumberOrdersDelete(ctx context.Context, cmd *cli.Command) error {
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
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingHostedNumberOrders.Delete(ctx, cmd.Value("id").(string), options...)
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
		Title:          "messaging-hosted-number-orders delete",
		Transform:      transform,
	})
}

func handleMessagingHostedNumberOrdersCheckEligibility(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MessagingHostedNumberOrderCheckEligibilityParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingHostedNumberOrders.CheckEligibility(ctx, params, options...)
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
		Title:          "messaging-hosted-number-orders check-eligibility",
		Transform:      transform,
	})
}

func handleMessagingHostedNumberOrdersCreateVerificationCodes(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.MessagingHostedNumberOrderNewVerificationCodesParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingHostedNumberOrders.NewVerificationCodes(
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
		Title:          "messaging-hosted-number-orders create-verification-codes",
		Transform:      transform,
	})
}

func handleMessagingHostedNumberOrdersValidateCodes(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.MessagingHostedNumberOrderValidateCodesParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingHostedNumberOrders.ValidateCodes(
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
		Title:          "messaging-hosted-number-orders validate-codes",
		Transform:      transform,
	})
}
