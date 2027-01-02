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

var messaging10dlcPhoneNumberCampaignsCreate = cli.Command{
	Name:        "create",
	Usage:       "Assigns a phone number to a 10DLC campaign. The assignment controls which\nregistered campaign is used for traffic from that number.",
	Description: "Assigns a phone number to a 10DLC campaign. The assignment controls which\nregistered campaign is used for traffic from that number.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "campaign-id",
			Usage:    "The ID of the campaign you want to link to the specified phone number.",
			Required: true,
			BodyPath: "campaignId",
		},
		&requestflag.Flag[string]{
			Name:     "phone-number",
			Usage:    "The phone number you want to link to a specified campaign.",
			Required: true,
			BodyPath: "phoneNumber",
		},
	},
	Action:          handleMessaging10dlcPhoneNumberCampaignsCreate,
	HideHelpCommand: true,
}

var messaging10dlcPhoneNumberCampaignsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Retrieve an individual phone number/campaign assignment by `phoneNumber`.",
	Description: "Retrieve an individual phone number/campaign assignment by `phoneNumber`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "phone-number",
			Required:  true,
			PathParam: "phoneNumber",
		},
	},
	Action:          handleMessaging10dlcPhoneNumberCampaignsRetrieve,
	HideHelpCommand: true,
}

var messaging10dlcPhoneNumberCampaignsUpdate = cli.Command{
	Name:        "update",
	Usage:       "Replaces the 10DLC campaign assignment for the specified phone number.",
	Description: "Replaces the 10DLC campaign assignment for the specified phone number.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "campaign-phone-number",
			Required:  true,
			PathParam: "phoneNumber",
		},
		&requestflag.Flag[string]{
			Name:     "campaign-id",
			Usage:    "The ID of the campaign you want to link to the specified phone number.",
			Required: true,
			BodyPath: "campaignId",
		},
		&requestflag.Flag[string]{
			Name:     "phone-number",
			Usage:    "The phone number you want to link to a specified campaign.",
			Required: true,
			BodyPath: "phoneNumber",
		},
	},
	Action:          handleMessaging10dlcPhoneNumberCampaignsUpdate,
	HideHelpCommand: true,
}

var messaging10dlcPhoneNumberCampaignsList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "Returns phone-number-to-campaign assignments for the authenticated account.\nApply the documented filters and pagination parameters to narrow the result set.",
	Description: "Returns phone-number-to-campaign assignments for the authenticated account.\nApply the documented filters and pagination parameters to narrow the result set.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Originally: filter[telnyx_campaign_id], filter[telnyx_brand_id], filter[tcr_campaign_id], filter[tcr_brand_id]",
			QueryPath: "filter",
		},
		&requestflag.Flag[int64]{
			Name:      "page",
			Usage:     "Page number to retrieve (1-based).",
			Default:   1,
			QueryPath: "page",
		},
		&requestflag.Flag[int64]{
			Name:      "records-per-page",
			Usage:     "Number of records to return per page.",
			Default:   20,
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
	Action:          handleMessaging10dlcPhoneNumberCampaignsList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[string]{
			Name:       "filter.tcr-brand-id",
			Usage:      "Filter results by the TCR Brand id",
			InnerField: "tcr_brand_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.tcr-campaign-id",
			Usage:      "Filter results by the TCR Campaign id",
			InnerField: "tcr_campaign_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.telnyx-brand-id",
			Usage:      "Filter results by the Telnyx Brand id",
			InnerField: "telnyx_brand_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.telnyx-campaign-id",
			Usage:      "Filter results by the Telnyx Campaign id",
			InnerField: "telnyx_campaign_id",
		},
	},
})

var messaging10dlcPhoneNumberCampaignsDelete = cli.Command{
	Name:        "delete",
	Usage:       "This endpoint allows you to remove a campaign assignment from the supplied\n`phoneNumber`.",
	Description: "This endpoint allows you to remove a campaign assignment from the supplied\n`phoneNumber`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "phone-number",
			Required:  true,
			PathParam: "phoneNumber",
		},
	},
	Action:          handleMessaging10dlcPhoneNumberCampaignsDelete,
	HideHelpCommand: true,
}

func handleMessaging10dlcPhoneNumberCampaignsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.Messaging10dlcPhoneNumberCampaignNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messaging10dlc.PhoneNumberCampaigns.New(ctx, params, options...)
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
		Title:          "messaging-10dlc:phone-number-campaigns create",
		Transform:      transform,
	})
}

func handleMessaging10dlcPhoneNumberCampaignsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("phone-number") && len(unusedArgs) > 0 {
		cmd.Set("phone-number", unusedArgs[0])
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
	_, err = client.Messaging10dlc.PhoneNumberCampaigns.Get(ctx, cmd.Value("phone-number").(string), options...)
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
		Title:          "messaging-10dlc:phone-number-campaigns retrieve",
		Transform:      transform,
	})
}

func handleMessaging10dlcPhoneNumberCampaignsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("campaign-phone-number") && len(unusedArgs) > 0 {
		cmd.Set("campaign-phone-number", unusedArgs[0])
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

	params := telnyx.Messaging10dlcPhoneNumberCampaignUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messaging10dlc.PhoneNumberCampaigns.Update(
		ctx,
		cmd.Value("campaign-phone-number").(string),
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
		Title:          "messaging-10dlc:phone-number-campaigns update",
		Transform:      transform,
	})
}

func handleMessaging10dlcPhoneNumberCampaignsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.Messaging10dlcPhoneNumberCampaignListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Messaging10dlc.PhoneNumberCampaigns.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-10dlc:phone-number-campaigns list",
			Transform:      transform,
		})
	} else {
		iter := client.Messaging10dlc.PhoneNumberCampaigns.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-10dlc:phone-number-campaigns list",
			Transform:      transform,
		})
	}
}

func handleMessaging10dlcPhoneNumberCampaignsDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("phone-number") && len(unusedArgs) > 0 {
		cmd.Set("phone-number", unusedArgs[0])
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
	_, err = client.Messaging10dlc.PhoneNumberCampaigns.Delete(ctx, cmd.Value("phone-number").(string), options...)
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
		Title:          "messaging-10dlc:phone-number-campaigns delete",
		Transform:      transform,
	})
}
