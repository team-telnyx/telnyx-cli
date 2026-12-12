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

var simCardDataUsageNotificationsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Creates a new SIM card data usage notification.",
	Description: "Creates a new SIM card data usage notification.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "sim-card-id",
			Usage:    "The identification UUID of the related SIM card resource.",
			Required: true,
			BodyPath: "sim_card_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "threshold",
			Usage:    "Data usage threshold that will trigger the notification.",
			Required: true,
			BodyPath: "threshold",
		},
	},
	Action:          handleSimCardDataUsageNotificationsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"threshold": {
		&requestflag.InnerFlag[string]{
			Name:       "threshold.amount",
			InnerField: "amount",
		},
		&requestflag.InnerFlag[string]{
			Name:       "threshold.unit",
			Usage:      `Allowed values: "MB", "GB".`,
			InnerField: "unit",
		},
	},
})

var simCardDataUsageNotificationsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Get a single SIM Card Data Usage Notification.",
	Description: "Get a single SIM Card Data Usage Notification.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleSimCardDataUsageNotificationsRetrieve,
	HideHelpCommand: true,
}

var simCardDataUsageNotificationsUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:        "update",
	Usage:       "Updates information for a SIM Card Data Usage Notification.",
	Description: "Updates information for a SIM Card Data Usage Notification.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sim-card-data-usage-notification-id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "sim-card-id",
			Usage:    "The identification UUID of the related SIM card resource.",
			BodyPath: "sim_card_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "threshold",
			Usage:    "Data usage threshold that will trigger the notification.",
			BodyPath: "threshold",
		},
	},
	Action:          handleSimCardDataUsageNotificationsUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"threshold": {
		&requestflag.InnerFlag[string]{
			Name:       "threshold.amount",
			InnerField: "amount",
		},
		&requestflag.InnerFlag[string]{
			Name:       "threshold.unit",
			Usage:      `Allowed values: "MB", "GB".`,
			InnerField: "unit",
		},
	},
})

var simCardDataUsageNotificationsList = cli.Command{
	Name:        "list",
	Usage:       "Lists a paginated collection of SIM card data usage notifications. It enables\nexploring the collection using specific filters.",
	Description: "Lists a paginated collection of SIM card data usage notifications. It enables\nexploring the collection using specific filters.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "filter-sim-card-id",
			Usage:     "A valid SIM card ID.",
			QueryPath: "filter[sim_card_id]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "The page number to load.",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "The size of the page.",
			Default:   20,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleSimCardDataUsageNotificationsList,
	HideHelpCommand: true,
}

var simCardDataUsageNotificationsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Delete the SIM Card Data Usage Notification.",
	Description: "Delete the SIM Card Data Usage Notification.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleSimCardDataUsageNotificationsDelete,
	HideHelpCommand: true,
}

func handleSimCardDataUsageNotificationsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SimCardDataUsageNotificationNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SimCardDataUsageNotifications.New(ctx, params, options...)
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
		Title:          "sim-card-data-usage-notifications create",
		Transform:      transform,
	})
}

func handleSimCardDataUsageNotificationsRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.SimCardDataUsageNotifications.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "sim-card-data-usage-notifications retrieve",
		Transform:      transform,
	})
}

func handleSimCardDataUsageNotificationsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("sim-card-data-usage-notification-id") && len(unusedArgs) > 0 {
		cmd.Set("sim-card-data-usage-notification-id", unusedArgs[0])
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

	params := telnyx.SimCardDataUsageNotificationUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SimCardDataUsageNotifications.Update(
		ctx,
		cmd.Value("sim-card-data-usage-notification-id").(string),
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
		Title:          "sim-card-data-usage-notifications update",
		Transform:      transform,
	})
}

func handleSimCardDataUsageNotificationsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SimCardDataUsageNotificationListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.SimCardDataUsageNotifications.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "sim-card-data-usage-notifications list",
			Transform:      transform,
		})
	} else {
		iter := client.SimCardDataUsageNotifications.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "sim-card-data-usage-notifications list",
			Transform:      transform,
		})
	}
}

func handleSimCardDataUsageNotificationsDelete(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.SimCardDataUsageNotifications.Delete(ctx, cmd.Value("id").(string), options...)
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
		Title:          "sim-card-data-usage-notifications delete",
		Transform:      transform,
	})
}
