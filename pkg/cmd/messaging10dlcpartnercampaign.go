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

var messaging10dlcPartnerCampaignsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Retrieve campaign details by `campaignId`.",
	Description: "Retrieve campaign details by `campaignId`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "campaign-id",
			Required:  true,
			PathParam: "campaignId",
		},
	},
	Action:          handleMessaging10dlcPartnerCampaignsRetrieve,
	HideHelpCommand: true,
}

var messaging10dlcPartnerCampaignsUpdate = cli.Command{
	Name:        "update",
	Usage:       "Update campaign details by `campaignId`. **Please note:** Only webhook urls are\neditable.",
	Description: "Update campaign details by `campaignId`. **Please note:** Only webhook urls are\neditable.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "campaign-id",
			Required:  true,
			PathParam: "campaignId",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-failover-url",
			Usage:    "Webhook failover to which campaign status updates are sent.",
			BodyPath: "webhookFailoverURL",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-url",
			Usage:    "Webhook to which campaign status updates are sent.",
			BodyPath: "webhookURL",
		},
	},
	Action:          handleMessaging10dlcPartnerCampaignsUpdate,
	HideHelpCommand: true,
}

var messaging10dlcPartnerCampaignsList = cli.Command{
	Name:        "list",
	Usage:       "Retrieve all partner campaigns you have shared to Telnyx in a paginated fashion.",
	Description: "Retrieve all partner campaigns you have shared to Telnyx in a paginated fashion.\n\nThis endpoint is currently limited to only returning shared campaigns that\nTelnyx has accepted. In other words, shared but pending campaigns are currently\nomitted from the response from this endpoint.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[int64]{
			Name:      "page",
			Usage:     "The 1-indexed page number to get. The default value is `1`.",
			Default:   1,
			QueryPath: "page",
		},
		&requestflag.Flag[int64]{
			Name:      "records-per-page",
			Usage:     "The amount of records per page, limited to between 1 and 500 inclusive. The default value is `10`.",
			Default:   10,
			QueryPath: "recordsPerPage",
		},
		&requestflag.Flag[string]{
			Name:      "sort",
			Usage:     "Specifies the sort order for results. If not given, results are sorted by createdAt in descending order.",
			Default:   "-createdAt",
			QueryPath: "sort",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleMessaging10dlcPartnerCampaignsList,
	HideHelpCommand: true,
}

var messaging10dlcPartnerCampaignsListSharedByMe = cli.Command{
	Name:        "list-shared-by-me",
	Usage:       "Get all partner campaigns you have shared to Telnyx in a paginated fashion",
	Description: "Get all partner campaigns you have shared to Telnyx in a paginated fashion\n\nThis endpoint is currently limited to only returning shared campaigns that\nTelnyx has accepted. In other words, shared but pending campaigns are currently\nomitted from the response from this endpoint.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[int64]{
			Name:      "page",
			Usage:     "The 1-indexed page number to get. The default value is `1`.",
			Default:   1,
			QueryPath: "page",
		},
		&requestflag.Flag[int64]{
			Name:      "records-per-page",
			Usage:     "The amount of records per page, limited to between 1 and 500 inclusive. The default value is `10`.",
			Default:   10,
			QueryPath: "recordsPerPage",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleMessaging10dlcPartnerCampaignsListSharedByMe,
	HideHelpCommand: true,
}

var messaging10dlcPartnerCampaignsRetrieveSharingStatus = cli.Command{
	Name:        "retrieve-sharing-status",
	Usage:       "Returns the partner-sharing state for the specified campaign.",
	Description: "Returns the partner-sharing state for the specified campaign.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "campaign-id",
			Usage:     "ID of the campaign in question",
			Required:  true,
			PathParam: "campaignId",
		},
	},
	Action:          handleMessaging10dlcPartnerCampaignsRetrieveSharingStatus,
	HideHelpCommand: true,
}

func handleMessaging10dlcPartnerCampaignsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("campaign-id") && len(unusedArgs) > 0 {
		cmd.Set("campaign-id", unusedArgs[0])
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
	_, err = client.Messaging10dlc.PartnerCampaigns.Get(ctx, cmd.Value("campaign-id").(string), options...)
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
		Title:          "messaging-10dlc:partner-campaigns retrieve",
		Transform:      transform,
	})
}

func handleMessaging10dlcPartnerCampaignsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("campaign-id") && len(unusedArgs) > 0 {
		cmd.Set("campaign-id", unusedArgs[0])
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

	params := telnyx.Messaging10dlcPartnerCampaignUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messaging10dlc.PartnerCampaigns.Update(
		ctx,
		cmd.Value("campaign-id").(string),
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
		Title:          "messaging-10dlc:partner-campaigns update",
		Transform:      transform,
	})
}

func handleMessaging10dlcPartnerCampaignsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.Messaging10dlcPartnerCampaignListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Messaging10dlc.PartnerCampaigns.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-10dlc:partner-campaigns list",
			Transform:      transform,
		})
	} else {
		iter := client.Messaging10dlc.PartnerCampaigns.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-10dlc:partner-campaigns list",
			Transform:      transform,
		})
	}
}

func handleMessaging10dlcPartnerCampaignsListSharedByMe(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.Messaging10dlcPartnerCampaignListSharedByMeParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Messaging10dlc.PartnerCampaigns.ListSharedByMe(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-10dlc:partner-campaigns list-shared-by-me",
			Transform:      transform,
		})
	} else {
		iter := client.Messaging10dlc.PartnerCampaigns.ListSharedByMeAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-10dlc:partner-campaigns list-shared-by-me",
			Transform:      transform,
		})
	}
}

func handleMessaging10dlcPartnerCampaignsRetrieveSharingStatus(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("campaign-id") && len(unusedArgs) > 0 {
		cmd.Set("campaign-id", unusedArgs[0])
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
	_, err = client.Messaging10dlc.PartnerCampaigns.GetSharingStatus(ctx, cmd.Value("campaign-id").(string), options...)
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
		Title:          "messaging-10dlc:partner-campaigns retrieve-sharing-status",
		Transform:      transform,
	})
}
