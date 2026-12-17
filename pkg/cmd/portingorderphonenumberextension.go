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

var portingOrdersPhoneNumberExtensionsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Creates a phone number extension on the porting order, mapping extension ranges\nto one of the order's phone numbers.",
	Description: "Creates a phone number extension on the porting order, mapping extension ranges\nto one of the order's phone numbers.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "porting-order-id",
			Required:  true,
			PathParam: "porting_order_id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "activation-range",
			Usage:    "Specifies the activation ranges for this porting phone number extension. The activation range must be within the extension range and should not overlap with other activation ranges.",
			Required: true,
			BodyPath: "activation_ranges",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "extension-range",
			Required: true,
			BodyPath: "extension_range",
		},
		&requestflag.Flag[string]{
			Name:     "porting-phone-number-id",
			Usage:    "Identifies the porting phone number associated with this porting phone number extension.",
			Required: true,
			BodyPath: "porting_phone_number_id",
		},
	},
	Action:          handlePortingOrdersPhoneNumberExtensionsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"activation-range": {
		&requestflag.InnerFlag[int64]{
			Name:       "activation-range.end-at",
			Usage:      "Specifies the end of the activation range. It must be no more than the end of the extension range.",
			InnerField: "end_at",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "activation-range.start-at",
			Usage:      "Specifies the start of the activation range. Must be greater or equal the start of the extension range.",
			InnerField: "start_at",
		},
	},
	"extension-range": {
		&requestflag.InnerFlag[int64]{
			Name:       "extension-range.end-at",
			Usage:      "Specifies the end of the extension range for this porting phone number extension.",
			InnerField: "end_at",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "extension-range.start-at",
			Usage:      "Specifies the start of the extension range for this porting phone number extension.",
			InnerField: "start_at",
		},
	},
})

var portingOrdersPhoneNumberExtensionsList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "Returns a list of all phone number extensions of a porting order.",
	Description: "Returns a list of all phone number extensions of a porting order.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "porting-order-id",
			Required:  true,
			PathParam: "porting_order_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Originally: filter[porting_phone_number_id]",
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
		&requestflag.Flag[map[string]any]{
			Name:      "sort",
			Usage:     "Consolidated sort parameter (deepObject style). Originally: sort[value]",
			QueryPath: "sort",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handlePortingOrdersPhoneNumberExtensionsList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[string]{
			Name:       "filter.porting-phone-number-id",
			Usage:      "Filter results by porting phone number id",
			InnerField: "porting_phone_number_id",
		},
	},
	"sort": {
		&requestflag.InnerFlag[string]{
			Name:       "sort.value",
			Usage:      "Specifies the sort order for results. If not given, results are sorted by created_at in descending order",
			InnerField: "value",
		},
	},
})

var portingOrdersPhoneNumberExtensionsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Deletes the specified phone number extension from the porting order.",
	Description: "Deletes the specified phone number extension from the porting order.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "porting-order-id",
			Required:  true,
			PathParam: "porting_order_id",
		},
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handlePortingOrdersPhoneNumberExtensionsDelete,
	HideHelpCommand: true,
}

func handlePortingOrdersPhoneNumberExtensionsCreate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("porting-order-id") && len(unusedArgs) > 0 {
		cmd.Set("porting-order-id", unusedArgs[0])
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

	params := telnyx.PortingOrderPhoneNumberExtensionNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.PortingOrders.PhoneNumberExtensions.New(
		ctx,
		cmd.Value("porting-order-id").(string),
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
		Title:          "porting-orders:phone-number-extensions create",
		Transform:      transform,
	})
}

func handlePortingOrdersPhoneNumberExtensionsList(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("porting-order-id") && len(unusedArgs) > 0 {
		cmd.Set("porting-order-id", unusedArgs[0])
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

	params := telnyx.PortingOrderPhoneNumberExtensionListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.PortingOrders.PhoneNumberExtensions.List(
			ctx,
			cmd.Value("porting-order-id").(string),
			params,
			options...,
		)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "porting-orders:phone-number-extensions list",
			Transform:      transform,
		})
	} else {
		iter := client.PortingOrders.PhoneNumberExtensions.ListAutoPaging(
			ctx,
			cmd.Value("porting-order-id").(string),
			params,
			options...,
		)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "porting-orders:phone-number-extensions list",
			Transform:      transform,
		})
	}
}

func handlePortingOrdersPhoneNumberExtensionsDelete(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.PortingOrderPhoneNumberExtensionDeleteParams{
		PortingOrderID: cmd.Value("porting-order-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.PortingOrders.PhoneNumberExtensions.Delete(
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
		Title:          "porting-orders:phone-number-extensions delete",
		Transform:      transform,
	})
}
