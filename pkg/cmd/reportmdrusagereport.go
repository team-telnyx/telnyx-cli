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

var reportsMdrUsageReportsCreate = cli.Command{
	Name:        "create",
	Usage:       "Submit request for new new messaging usage report. This endpoint will pull and\naggregate messaging data in specified time period.",
	Description: "Submit request for new new messaging usage report. This endpoint will pull and\naggregate messaging data in specified time period.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "aggregation-type",
			Usage:    `Allowed values: "NO_AGGREGATION", "PROFILE", "TAGS".`,
			Required: true,
			BodyPath: "aggregation_type",
		},
		&requestflag.Flag[any]{
			Name:     "end-date",
			Required: true,
			BodyPath: "end_date",
		},
		&requestflag.Flag[any]{
			Name:     "start-date",
			Required: true,
			BodyPath: "start_date",
		},
		&requestflag.Flag[string]{
			Name:     "profiles",
			BodyPath: "profiles",
		},
	},
	Action:          handleReportsMdrUsageReportsCreate,
	HideHelpCommand: true,
}

var reportsMdrUsageReportsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Fetch a single messaging usage report by id",
	Description: "Fetch a single messaging usage report by id",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleReportsMdrUsageReportsRetrieve,
	HideHelpCommand: true,
}

var reportsMdrUsageReportsList = cli.Command{
	Name:        "list",
	Usage:       "Fetch all messaging usage reports. Usage reports are aggregated messaging data\nfor specified time period and breakdown",
	Description: "Fetch all messaging usage reports. Usage reports are aggregated messaging data\nfor specified time period and breakdown\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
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
	Action:          handleReportsMdrUsageReportsList,
	HideHelpCommand: true,
}

var reportsMdrUsageReportsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Permanently deletes the specified messaging usage report by its identifier.",
	Description: "Permanently deletes the specified messaging usage report by its identifier.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleReportsMdrUsageReportsDelete,
	HideHelpCommand: true,
}

var reportsMdrUsageReportsFetchSync = cli.Command{
	Name:        "fetch-sync",
	Usage:       "Generate and fetch messaging usage report synchronously. This endpoint will both\ngenerate and fetch the messaging report over a specified time period. No polling\nis necessary but the response may take up to a couple of minutes.",
	Description: "Generate and fetch messaging usage report synchronously. This endpoint will both\ngenerate and fetch the messaging report over a specified time period. No polling\nis necessary but the response may take up to a couple of minutes.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "aggregation-type",
			Usage:     "Type of aggregation to apply to the results.",
			Required:  true,
			QueryPath: "aggregation_type",
		},
		&requestflag.Flag[any]{
			Name:      "end-date",
			Usage:     "End of the date range filter (inclusive, ISO 8601).",
			QueryPath: "end_date",
		},
		&requestflag.Flag[[]string]{
			Name:      "profile",
			Usage:     "Filter results by profile.",
			QueryPath: "profiles",
		},
		&requestflag.Flag[any]{
			Name:      "start-date",
			Usage:     "Start of the date range filter (inclusive, ISO 8601).",
			QueryPath: "start_date",
		},
	},
	Action:          handleReportsMdrUsageReportsFetchSync,
	HideHelpCommand: true,
}

func handleReportsMdrUsageReportsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ReportMdrUsageReportNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Reports.MdrUsageReports.New(ctx, params, options...)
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
		Title:          "reports:mdr-usage-reports create",
		Transform:      transform,
	})
}

func handleReportsMdrUsageReportsRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Reports.MdrUsageReports.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "reports:mdr-usage-reports retrieve",
		Transform:      transform,
	})
}

func handleReportsMdrUsageReportsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ReportMdrUsageReportListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Reports.MdrUsageReports.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "reports:mdr-usage-reports list",
			Transform:      transform,
		})
	} else {
		iter := client.Reports.MdrUsageReports.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "reports:mdr-usage-reports list",
			Transform:      transform,
		})
	}
}

func handleReportsMdrUsageReportsDelete(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Reports.MdrUsageReports.Delete(ctx, cmd.Value("id").(string), options...)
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
		Title:          "reports:mdr-usage-reports delete",
		Transform:      transform,
	})
}

func handleReportsMdrUsageReportsFetchSync(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ReportMdrUsageReportFetchSyncParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Reports.MdrUsageReports.FetchSync(ctx, params, options...)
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
		Title:          "reports:mdr-usage-reports fetch-sync",
		Transform:      transform,
	})
}
