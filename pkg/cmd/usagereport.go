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

var usageReportsList = cli.Command{
	Name:        "list",
	Usage:       "Get Telnyx usage data by product, broken out by the specified dimensions",
	Description: "Get Telnyx usage data by product, broken out by the specified dimensions\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]string]{
			Name:      "dimension",
			Usage:     "Breakout by specified product dimensions",
			Required:  true,
			QueryPath: "dimensions",
		},
		&requestflag.Flag[[]string]{
			Name:      "metric",
			Usage:     "Specified product usage values",
			Required:  true,
			QueryPath: "metrics",
		},
		&requestflag.Flag[string]{
			Name:      "product",
			Usage:     "Product to report on, for example `sip-trunking` or `messaging`. The valid values are the `product` values returned by `GET /usage_reports/options`; `GET /usage_reports/summary` returns the products with usage in a time range.",
			Required:  true,
			QueryPath: "product",
		},
		&requestflag.Flag[string]{
			Name:      "date-range",
			Usage:     "A more user-friendly way to specify the timespan you want to filter by. More options can be found in the Telnyx API Reference docs.",
			QueryPath: "date_range",
		},
		&requestflag.Flag[string]{
			Name:      "end-date",
			Usage:     "The end date for the time range you are interested in. The maximum time range is 31 days. Format: YYYY-MM-DDTHH:mm:ssZ",
			QueryPath: "end_date",
		},
		&requestflag.Flag[string]{
			Name:      "filter",
			Usage:     "Filter records on dimensions",
			QueryPath: "filter",
		},
		&requestflag.Flag[string]{
			Name:      "format",
			Usage:     "Specify the response format (csv or json). JSON is returned by default, even if not specified.",
			QueryPath: "format",
		},
		&requestflag.Flag[bool]{
			Name:      "managed-accounts",
			Usage:     "Return the aggregations for all Managed Accounts under the user making the request.",
			QueryPath: "managed_accounts",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			QueryPath: "page[size]",
		},
		&requestflag.Flag[[]string]{
			Name:      "sort",
			Usage:     "Specifies the sort order for results",
			QueryPath: "sort",
		},
		&requestflag.Flag[string]{
			Name:      "start-date",
			Usage:     "The start date for the time range you are interested in. The maximum time range is 31 days. Format: YYYY-MM-DDTHH:mm:ssZ",
			QueryPath: "start_date",
		},
		&requestflag.Flag[string]{
			Name:       "authorization-bearer",
			Usage:      "Authenticates the request with your Telnyx API V2 KEY",
			HeaderPath: "authorization_bearer",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleUsageReportsList,
	HideHelpCommand: true,
}

var usageReportsGetOptions = cli.Command{
	Name:        "get-options",
	Usage:       "Get the Usage Reports options for querying usage, including the products\navailable and their respective metrics and dimensions",
	Description: "Get the Usage Reports options for querying usage, including the products\navailable and their respective metrics and dimensions",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "product",
			Usage:     "Product to return options (dimensions and metrics) for, for example `sip-trunking` or `messaging`. Omit it to return every product, which is the full list of valid `product` values.",
			QueryPath: "product",
		},
		&requestflag.Flag[string]{
			Name:       "authorization-bearer",
			Usage:      "Authenticates the request with your Telnyx API V2 KEY",
			HeaderPath: "authorization_bearer",
		},
	},
	Action:          handleUsageReportsGetOptions,
	HideHelpCommand: true,
}

var usageReportsRetrieveSummary = cli.Command{
	Name:        "retrieve-summary",
	Usage:       "List the products the account has usage on in the time range, with the record\ncount and the total cost in each currency. Products with no usage are omitted.\nUse it to find which products to request from the usage reports endpoint.",
	Description: "List the products the account has usage on in the time range, with the record\ncount and the total cost in each currency. Products with no usage are omitted.\nUse it to find which products to request from the usage reports endpoint.\n\nProvide either `date_range` or both `start_date` and `end_date`. The time range\ncan span at most 31 days. Usage is counted by the hour, so the range is widened\nto whole UTC hours, and `meta` returns the range that was counted.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "date-range",
			Usage:     "A date literal that sets the time range, used instead of `start_date` and `end_date`. The range it resolves to can span at most 31 days.",
			QueryPath: "date_range",
		},
		&requestflag.Flag[string]{
			Name:      "end-date",
			Usage:     "The end of the time range (exclusive). Usage is counted by the hour, so an hour that starts before the end is included in full. The maximum time range is 31 days. Format: YYYY-MM-DDTHH:mm:ssZ",
			QueryPath: "end_date",
		},
		&requestflag.Flag[string]{
			Name:      "start-date",
			Usage:     "The start of the time range. Usage is counted by the hour, so the start is rounded down to the hour. The maximum time range is 31 days. Format: YYYY-MM-DDTHH:mm:ssZ",
			QueryPath: "start_date",
		},
		&requestflag.Flag[string]{
			Name:       "authorization-bearer",
			Usage:      "Authenticates the request with your Telnyx API V2 KEY",
			HeaderPath: "authorization_bearer",
		},
	},
	Action:          handleUsageReportsRetrieveSummary,
	HideHelpCommand: true,
}

func handleUsageReportsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.UsageReportListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.UsageReports.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "usage-reports list",
			Transform:      transform,
		})
	} else {
		iter := client.UsageReports.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "usage-reports list",
			Transform:      transform,
		})
	}
}

func handleUsageReportsGetOptions(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.UsageReportGetOptionsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.UsageReports.GetOptions(ctx, params, options...)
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
		Title:          "usage-reports get-options",
		Transform:      transform,
	})
}

func handleUsageReportsRetrieveSummary(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.UsageReportGetSummaryParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.UsageReports.GetSummary(ctx, params, options...)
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
		Title:          "usage-reports retrieve-summary",
		Transform:      transform,
	})
}
