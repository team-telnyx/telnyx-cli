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

var numberOrdersCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Creates an order to purchase the specified phone numbers and returns the created\norder. Track fulfillment through the order's status.",
	Description: "Creates an order to purchase the specified phone numbers and returns the created\norder. Track fulfillment through the order's status.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "billing-group-id",
			Usage:    "Identifies the billing group associated with the phone number.",
			BodyPath: "billing_group_id",
		},
		&requestflag.Flag[string]{
			Name:     "connection-id",
			Usage:    "Identifies the connection associated with this phone number.",
			BodyPath: "connection_id",
		},
		&requestflag.Flag[string]{
			Name:     "customer-reference",
			Usage:    "A customer reference string for customer look ups.",
			BodyPath: "customer_reference",
		},
		&requestflag.Flag[string]{
			Name:     "messaging-profile-id",
			Usage:    "Identifies the messaging profile associated with the phone number.",
			BodyPath: "messaging_profile_id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "phone-number",
			BodyPath: "phone_numbers",
		},
	},
	Action:          handleNumberOrdersCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"phone-number": {
		&requestflag.InnerFlag[string]{
			Name:       "phone-number.phone-number",
			Usage:      "e164_phone_number",
			InnerField: "phone_number",
		},
		&requestflag.InnerFlag[string]{
			Name:       "phone-number.bundle-id",
			Usage:      "ID of bundle to associate the number to",
			InnerField: "bundle_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "phone-number.requirement-group-id",
			Usage:      "ID of requirement group to use to satisfy number requirements",
			InnerField: "requirement_group_id",
		},
	},
})

var numberOrdersRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the details of an existing phone number order, including its status and\nthe numbers included.",
	Description: "Returns the details of an existing phone number order, including its status and\nthe numbers included.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "number-order-id",
			Required:  true,
			PathParam: "number_order_id",
		},
	},
	Action:          handleNumberOrdersRetrieve,
	HideHelpCommand: true,
}

var numberOrdersUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:        "update",
	Usage:       "Updates an existing phone number order, for example to satisfy regulatory\nrequirements attached to the order, and returns the updated order.",
	Description: "Updates an existing phone number order, for example to satisfy regulatory\nrequirements attached to the order, and returns the updated order.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "number-order-id",
			Required:  true,
			PathParam: "number_order_id",
		},
		&requestflag.Flag[string]{
			Name:     "customer-reference",
			Usage:    "A customer reference string for customer look ups.",
			BodyPath: "customer_reference",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "regulatory-requirement",
			BodyPath: "regulatory_requirements",
		},
	},
	Action:          handleNumberOrdersUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"regulatory-requirement": {
		&requestflag.InnerFlag[string]{
			Name:       "regulatory-requirement.field-value",
			Usage:      "The value of the requirement. For address and document requirements, this should be the ID of the resource. For textual, this should be the value of the requirement.",
			InnerField: "field_value",
		},
		&requestflag.InnerFlag[string]{
			Name:       "regulatory-requirement.requirement-id",
			Usage:      "Unique id for a requirement.",
			InnerField: "requirement_id",
		},
	},
})

var numberOrdersList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "Returns a paginated list of your phone number orders, with support for\nfiltering.",
	Description: "Returns a paginated list of your phone number orders, with support for\nfiltering.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Originally: filter[status], filter[created_at], filter[phone_numbers_count], filter[customer_reference], filter[requirements_met]",
			QueryPath: "filter",
		},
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
	Action:          handleNumberOrdersList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.created-at",
			Usage:      "Filter number orders by date range.",
			InnerField: "created_at",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.customer-reference",
			Usage:      "Filter number orders via the customer reference set.",
			InnerField: "customer_reference",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.phone-numbers-count",
			Usage:      "Filter number order with this amount of numbers",
			InnerField: "phone_numbers_count",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "filter.requirements-met",
			Usage:      "Filter number orders by requirements met.",
			InnerField: "requirements_met",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.status",
			Usage:      "Filter number orders by status.",
			InnerField: "status",
		},
	},
})

func handleNumberOrdersCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.NumberOrderNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.NumberOrders.New(ctx, params, options...)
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
		Title:          "number-orders create",
		Transform:      transform,
	})
}

func handleNumberOrdersRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("number-order-id") && len(unusedArgs) > 0 {
		cmd.Set("number-order-id", unusedArgs[0])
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
	_, err = client.NumberOrders.Get(ctx, cmd.Value("number-order-id").(string), options...)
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
		Title:          "number-orders retrieve",
		Transform:      transform,
	})
}

func handleNumberOrdersUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("number-order-id") && len(unusedArgs) > 0 {
		cmd.Set("number-order-id", unusedArgs[0])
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

	params := telnyx.NumberOrderUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.NumberOrders.Update(
		ctx,
		cmd.Value("number-order-id").(string),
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
		Title:          "number-orders update",
		Transform:      transform,
	})
}

func handleNumberOrdersList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.NumberOrderListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.NumberOrders.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "number-orders list",
			Transform:      transform,
		})
	} else {
		iter := client.NumberOrders.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "number-orders list",
			Transform:      transform,
		})
	}
}
