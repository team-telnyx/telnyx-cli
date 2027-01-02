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

var reportsCdrUsageReportsFetchSync = cli.Command{
	Name:        "fetch-sync",
	Usage:       "Generate and fetch voice usage report synchronously. This endpoint will both\ngenerate and fetch the voice report over a specified time period. No polling is\nnecessary but the response may take up to a couple of minutes.",
	Description: "Generate and fetch voice usage report synchronously. This endpoint will both\ngenerate and fetch the voice report over a specified time period. No polling is\nnecessary but the response may take up to a couple of minutes.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "aggregation-type",
			Usage:     "Type of aggregation to apply to the results.",
			Required:  true,
			QueryPath: "aggregation_type",
		},
		&requestflag.Flag[string]{
			Name:      "product-breakdown",
			Usage:     "Filter results by product breakdown.",
			Required:  true,
			QueryPath: "product_breakdown",
		},
		&requestflag.Flag[[]float64]{
			Name:      "connection",
			Usage:     "Filter results by connection.",
			QueryPath: "connections",
		},
		&requestflag.Flag[any]{
			Name:      "end-date",
			Usage:     "End of the date range filter (inclusive, ISO 8601).",
			QueryPath: "end_date",
		},
		&requestflag.Flag[any]{
			Name:      "start-date",
			Usage:     "Start of the date range filter (inclusive, ISO 8601).",
			QueryPath: "start_date",
		},
	},
	Action:          handleReportsCdrUsageReportsFetchSync,
	HideHelpCommand: true,
}

func handleReportsCdrUsageReportsFetchSync(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ReportCdrUsageReportFetchSyncParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Reports.CdrUsageReports.FetchSync(ctx, params, options...)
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
		Title:          "reports:cdr-usage-reports fetch-sync",
		Transform:      transform,
	})
}
