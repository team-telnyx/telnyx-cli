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

var portoutsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the portout request based on the ID provided",
	Description: "Returns the portout request based on the ID provided",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handlePortoutsRetrieve,
	HideHelpCommand: true,
}

var portoutsList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "Returns the portout requests according to filters. Carrier Port Out API\navailable. Please contact porting@telnyx.com.",
	Description: "Returns the portout requests according to filters. Carrier Port Out API\navailable. Please contact porting@telnyx.com.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Originally: filter[carrier_name], filter[country_code], filter[country_code_in], filter[foc_date], filter[inserted_at], filter[phone_number], filter[pon], filter[ported_out_at], filter[spid], filter[status], filter[status_in], filter[support_key]",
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
	Action:          handlePortoutsList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[string]{
			Name:       "filter.carrier-name",
			Usage:      "Filter by new carrier name.",
			InnerField: "carrier_name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.country-code",
			Usage:      "Filter by 2-letter country code",
			InnerField: "country_code",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "filter.country-code-in",
			Usage:      "Filter by a list of 2-letter country codes",
			InnerField: "country_code_in",
		},
		&requestflag.InnerFlag[any]{
			Name:       "filter.foc-date",
			Usage:      "Filter by foc_date. Matches all portouts with the same date",
			InnerField: "foc_date",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.inserted-at",
			Usage:      "Filter by inserted_at date range using nested operations",
			InnerField: "inserted_at",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.phone-number",
			Usage:      "Filter by a phone number on the portout. Matches all portouts with the phone number",
			InnerField: "phone_number",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.pon",
			Usage:      "Filter by Port Order Number (PON).",
			InnerField: "pon",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.ported-out-at",
			Usage:      "Filter by ported_out_at date range using nested operations",
			InnerField: "ported_out_at",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.spid",
			Usage:      "Filter by new carrier spid.",
			InnerField: "spid",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.status",
			Usage:      "Filter by portout status.",
			InnerField: "status",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "filter.status-in",
			Usage:      "Filter by a list of portout statuses",
			InnerField: "status_in",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.support-key",
			Usage:      "Filter by the portout's support_key",
			InnerField: "support_key",
		},
	},
})

var portoutsListRejectionCodes = requestflag.WithInnerFlags(cli.Command{
	Name:        "list-rejection-codes",
	Usage:       "Given a port-out ID, list rejection codes that are eligible for that port-out",
	Description: "Given a port-out ID, list rejection codes that are eligible for that port-out",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "portout-id",
			Required:  true,
			PathParam: "portout_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Originally: filter[code], filter[code][in]",
			QueryPath: "filter",
		},
	},
	Action:          handlePortoutsListRejectionCodes,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[any]{
			Name:       "filter.code",
			Usage:      "Filter rejections of a specific code",
			InnerField: "code",
		},
	},
})

var portoutsUpdateStatus = cli.Command{
	Name:        "update-status",
	Usage:       "Updates the status of the specified port-out request, using the status path\nsegment to authorize or reject the port-out.",
	Description: "Updates the status of the specified port-out request, using the status path\nsegment to authorize or reject the port-out.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "status",
			Usage:     `Allowed values: "authorized", "rejected-pending".`,
			Required:  true,
			PathParam: "status",
		},
		&requestflag.Flag[string]{
			Name:     "reason",
			Usage:    "Provide a reason if rejecting the port out request",
			Required: true,
			BodyPath: "reason",
		},
		&requestflag.Flag[bool]{
			Name:     "host-messaging",
			Usage:    "Indicates whether messaging services should be maintained with Telnyx after the port out completes",
			Default:  false,
			BodyPath: "host_messaging",
		},
	},
	Action:          handlePortoutsUpdateStatus,
	HideHelpCommand: true,
}

func handlePortoutsRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Portouts.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "portouts retrieve",
		Transform:      transform,
	})
}

func handlePortoutsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.PortoutListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Portouts.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "portouts list",
			Transform:      transform,
		})
	} else {
		iter := client.Portouts.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "portouts list",
			Transform:      transform,
		})
	}
}

func handlePortoutsListRejectionCodes(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("portout-id") && len(unusedArgs) > 0 {
		cmd.Set("portout-id", unusedArgs[0])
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

	params := telnyx.PortoutListRejectionCodesParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Portouts.ListRejectionCodes(
		ctx,
		cmd.Value("portout-id").(string),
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
		Title:          "portouts list-rejection-codes",
		Transform:      transform,
	})
}

func handlePortoutsUpdateStatus(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("status") && len(unusedArgs) > 0 {
		cmd.Set("status", unusedArgs[0])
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

	params := telnyx.PortoutUpdateStatusParams{
		ID: cmd.Value("id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Portouts.UpdateStatus(
		ctx,
		telnyx.PortoutUpdateStatusParamsStatus(cmd.Value("status").(string)),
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
		Title:          "portouts update-status",
		Transform:      transform,
	})
}
