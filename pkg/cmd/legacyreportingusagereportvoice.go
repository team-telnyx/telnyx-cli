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

var legacyReportingUsageReportsVoiceCreate = cli.Command{
	Name:        "create",
	Usage:       "Creates a new legacy usage V2 CDR report request with the specified filters",
	Description: "Creates a new legacy usage V2 CDR report request with the specified filters",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[any]{
			Name:     "end-time",
			Usage:    "End time in ISO format",
			Required: true,
			BodyPath: "end_time",
		},
		&requestflag.Flag[any]{
			Name:     "start-time",
			Usage:    "Start time in ISO format",
			Required: true,
			BodyPath: "start_time",
		},
		&requestflag.Flag[int64]{
			Name:     "aggregation-type",
			Usage:    "Aggregation type: All = 0, By Connections = 1, By Tags = 2, By Billing Group = 3",
			BodyPath: "aggregation_type",
		},
		&requestflag.Flag[[]int64]{
			Name:     "connection",
			Usage:    "List of connections to filter by",
			BodyPath: "connections",
		},
		&requestflag.Flag[[]string]{
			Name:     "managed-account",
			Usage:    "List of managed accounts to include",
			BodyPath: "managed_accounts",
		},
		&requestflag.Flag[int64]{
			Name:     "product-breakdown",
			Usage:    "Product breakdown type: No breakdown = 0, DID vs Toll-free = 1, Country = 2, DID vs Toll-free per Country = 3",
			BodyPath: "product_breakdown",
		},
		&requestflag.Flag[bool]{
			Name:     "select-all-managed-accounts",
			Usage:    "Whether to select all managed accounts",
			BodyPath: "select_all_managed_accounts",
		},
	},
	Action:          handleLegacyReportingUsageReportsVoiceCreate,
	HideHelpCommand: true,
}

var legacyReportingUsageReportsVoiceRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns a single CDR (Call Detail Record) usage report by its identifier,\nincluding its parameters and current status.",
	Description: "Returns a single CDR (Call Detail Record) usage report by its identifier,\nincluding its parameters and current status.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleLegacyReportingUsageReportsVoiceRetrieve,
	HideHelpCommand: true,
}

var legacyReportingUsageReportsVoiceList = cli.Command{
	Name:        "list",
	Usage:       "Fetch all previous requests for cdr usage reports.",
	Description: "Fetch all previous requests for cdr usage reports.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[int64]{
			Name:      "page",
			Usage:     "Page number",
			Default:   1,
			QueryPath: "page",
		},
		&requestflag.Flag[int64]{
			Name:      "per-page",
			Usage:     "Size of the page",
			Default:   20,
			QueryPath: "per_page",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleLegacyReportingUsageReportsVoiceList,
	HideHelpCommand: true,
}

var legacyReportingUsageReportsVoiceDelete = cli.Command{
	Name:        "delete",
	Usage:       "Deletes a specific V2 legacy usage CDR report request by ID",
	Description: "Deletes a specific V2 legacy usage CDR report request by ID",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleLegacyReportingUsageReportsVoiceDelete,
	HideHelpCommand: true,
}

func handleLegacyReportingUsageReportsVoiceCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.LegacyReportingUsageReportVoiceNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Legacy.Reporting.UsageReports.Voice.New(ctx, params, options...)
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
		Title:          "legacy:reporting:usage-reports:voice create",
		Transform:      transform,
	})
}

func handleLegacyReportingUsageReportsVoiceRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Legacy.Reporting.UsageReports.Voice.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "legacy:reporting:usage-reports:voice retrieve",
		Transform:      transform,
	})
}

func handleLegacyReportingUsageReportsVoiceList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.LegacyReportingUsageReportVoiceListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Legacy.Reporting.UsageReports.Voice.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "legacy:reporting:usage-reports:voice list",
			Transform:      transform,
		})
	} else {
		iter := client.Legacy.Reporting.UsageReports.Voice.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "legacy:reporting:usage-reports:voice list",
			Transform:      transform,
		})
	}
}

func handleLegacyReportingUsageReportsVoiceDelete(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Legacy.Reporting.UsageReports.Voice.Delete(ctx, cmd.Value("id").(string), options...)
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
		Title:          "legacy:reporting:usage-reports:voice delete",
		Transform:      transform,
	})
}
