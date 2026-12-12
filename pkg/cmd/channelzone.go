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

var channelZonesUpdate = cli.Command{
	Name:        "update",
	Usage:       "Update the number of Voice Channels for the Non-US Zones. This allows your\naccount to handle multiple simultaneous inbound calls to Non-US numbers. Use\nthis endpoint to increase or decrease your capacity based on expected call\nvolume.",
	Description: "Update the number of Voice Channels for the Non-US Zones. This allows your\naccount to handle multiple simultaneous inbound calls to Non-US numbers. Use\nthis endpoint to increase or decrease your capacity based on expected call\nvolume.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "channel-zone-id",
			Required:  true,
			PathParam: "channel_zone_id",
		},
		&requestflag.Flag[int64]{
			Name:     "channels",
			Usage:    "The number of reserved channels",
			Required: true,
			BodyPath: "channels",
		},
	},
	Action:          handleChannelZonesUpdate,
	HideHelpCommand: true,
}

var channelZonesList = cli.Command{
	Name:        "list",
	Usage:       "Returns the non-US voice channels for your account. voice channels allow you to\nuse Channel Billing for calls to your Telnyx phone numbers. Please check the\n<a href=\"https://support.telnyx.com/en/articles/8428806-global-channel-billing\">Telnyx\nSupport Articles</a> section for full information and examples of how to utilize\nChannel Billing.",
	Description: "Returns the non-US voice channels for your account. voice channels allow you to\nuse Channel Billing for calls to your Telnyx phone numbers. Please check the\n<a href=\"https://support.telnyx.com/en/articles/8428806-global-channel-billing\">Telnyx\nSupport Articles</a> section for full information and examples of how to utilize\nChannel Billing.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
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
	Action:          handleChannelZonesList,
	HideHelpCommand: true,
}

func handleChannelZonesUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("channel-zone-id") && len(unusedArgs) > 0 {
		cmd.Set("channel-zone-id", unusedArgs[0])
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

	params := telnyx.ChannelZoneUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.ChannelZones.Update(
		ctx,
		cmd.Value("channel-zone-id").(string),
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
		Title:          "channel-zones update",
		Transform:      transform,
	})
}

func handleChannelZonesList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ChannelZoneListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.ChannelZones.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "channel-zones list",
			Transform:      transform,
		})
	} else {
		iter := client.ChannelZones.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "channel-zones list",
			Transform:      transform,
		})
	}
}
