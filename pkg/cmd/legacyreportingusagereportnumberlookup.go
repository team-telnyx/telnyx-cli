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

var legacyReportingUsageReportsNumberLookupCreate = cli.Command{
	Name:        "create",
	Usage:       "Submits a new telco data (number lookup) usage report request. The report is\ngenerated asynchronously; retrieve it by its identifier once ready.",
	Description: "Submits a new telco data (number lookup) usage report request. The report is\ngenerated asynchronously; retrieve it by its identifier once ready.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "aggregation-type",
			Usage:    "Type of aggregation for the report",
			BodyPath: "aggregationType",
		},
		&requestflag.Flag[any]{
			Name:     "end-date",
			Usage:    "End date for the usage report",
			BodyPath: "endDate",
		},
		&requestflag.Flag[[]string]{
			Name:     "managed-account",
			Usage:    "List of managed accounts to include in the report",
			BodyPath: "managedAccounts",
		},
		&requestflag.Flag[any]{
			Name:     "start-date",
			Usage:    "Start date for the usage report",
			BodyPath: "startDate",
		},
	},
	Action:          handleLegacyReportingUsageReportsNumberLookupCreate,
	HideHelpCommand: true,
}

var legacyReportingUsageReportsNumberLookupRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Retrieve a specific telco data usage report by its ID",
	Description: "Retrieve a specific telco data usage report by its ID",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleLegacyReportingUsageReportsNumberLookupRetrieve,
	HideHelpCommand: true,
}

var legacyReportingUsageReportsNumberLookupList = cli.Command{
	Name:        "list",
	Usage:       "Retrieve a paginated list of telco data usage reports",
	Description: "Retrieve a paginated list of telco data usage reports\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[int64]{
			Name:      "page",
			Usage:     "Page number to retrieve (1-based).",
			QueryPath: "page",
		},
		&requestflag.Flag[int64]{
			Name:      "per-page",
			Usage:     "Filter results by per page.",
			QueryPath: "per_page",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleLegacyReportingUsageReportsNumberLookupList,
	HideHelpCommand: true,
}

var legacyReportingUsageReportsNumberLookupDelete = cli.Command{
	Name:        "delete",
	Usage:       "Delete a specific telco data usage report by its ID",
	Description: "Delete a specific telco data usage report by its ID",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleLegacyReportingUsageReportsNumberLookupDelete,
	HideHelpCommand: true,
}

func handleLegacyReportingUsageReportsNumberLookupCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.LegacyReportingUsageReportNumberLookupNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Legacy.Reporting.UsageReports.NumberLookup.New(ctx, params, options...)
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
		Title:          "legacy:reporting:usage-reports:number-lookup create",
		Transform:      transform,
	})
}

func handleLegacyReportingUsageReportsNumberLookupRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Legacy.Reporting.UsageReports.NumberLookup.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "legacy:reporting:usage-reports:number-lookup retrieve",
		Transform:      transform,
	})
}

func handleLegacyReportingUsageReportsNumberLookupList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.LegacyReportingUsageReportNumberLookupListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Legacy.Reporting.UsageReports.NumberLookup.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "legacy:reporting:usage-reports:number-lookup list",
			Transform:      transform,
		})
	} else {
		iter := client.Legacy.Reporting.UsageReports.NumberLookup.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "legacy:reporting:usage-reports:number-lookup list",
			Transform:      transform,
		})
	}
}

func handleLegacyReportingUsageReportsNumberLookupDelete(ctx context.Context, cmd *cli.Command) error {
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

	return client.Legacy.Reporting.UsageReports.NumberLookup.Delete(ctx, cmd.Value("id").(string), options...)
}
