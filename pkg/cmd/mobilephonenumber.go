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

var mobilePhoneNumbersRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Retrieve the details of a specific mobile phone number.",
	Description: "Retrieve the details of a specific mobile phone number.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleMobilePhoneNumbersRetrieve,
	HideHelpCommand: true,
}

var mobilePhoneNumbersUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:        "update",
	Usage:       "Update the settings of a specific mobile phone number.",
	Description: "Update the settings of a specific mobile phone number.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "call-forwarding",
			Usage:    "The call forwarding settings for this mobile phone number. Call forwarding is the same feature as on SIP trunking phone numbers.",
			BodyPath: "call_forwarding",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "call-recording",
			BodyPath: "call_recording",
		},
		&requestflag.Flag[bool]{
			Name:     "caller-id-name-enabled",
			BodyPath: "caller_id_name_enabled",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "cnam-listing",
			BodyPath: "cnam_listing",
		},
		&requestflag.Flag[*string]{
			Name:     "connection-id",
			BodyPath: "connection_id",
		},
		&requestflag.Flag[*string]{
			Name:     "customer-reference",
			BodyPath: "customer_reference",
		},
		&requestflag.Flag[bool]{
			Name:     "hd-voice-enabled",
			Usage:    "Enable or disable HD voice for the phone number.",
			BodyPath: "hd_voice_enabled",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "inbound",
			BodyPath: "inbound",
		},
		&requestflag.Flag[string]{
			Name:     "inbound-call-screening",
			Usage:    `Allowed values: "disabled", "reject_calls", "flag_calls".`,
			BodyPath: "inbound_call_screening",
		},
		&requestflag.Flag[bool]{
			Name:     "noise-suppression",
			BodyPath: "noise_suppression",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "outbound",
			BodyPath: "outbound",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			BodyPath: "tags",
		},
	},
	Action:          handleMobilePhoneNumbersUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"call-forwarding": {
		&requestflag.InnerFlag[bool]{
			Name:       "call-forwarding.call-forwarding-enabled",
			Usage:      "Indicates whether call forwarding is enabled for this number. Call forwarding takes effect when forwards_to and forwarding_type are set.",
			InnerField: "call_forwarding_enabled",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "call-forwarding.forwarding-type",
			Usage:      "Call forwarding type. 'forwards_to' must be set for this to have an effect.",
			InnerField: "forwarding_type",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "call-forwarding.forwards-to",
			Usage:      "The phone number to which inbound calls to this number are forwarded. Inbound calls will not be forwarded if this field is left blank. If set, must be a +E.164-formatted phone number.",
			InnerField: "forwards_to",
		},
	},
	"call-recording": {
		&requestflag.InnerFlag[string]{
			Name:       "call-recording.inbound-call-recording-channels",
			Usage:      `Allowed values: "single", "dual".`,
			InnerField: "inbound_call_recording_channels",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "call-recording.inbound-call-recording-enabled",
			InnerField: "inbound_call_recording_enabled",
		},
		&requestflag.InnerFlag[string]{
			Name:       "call-recording.inbound-call-recording-format",
			Usage:      `Allowed values: "wav", "mp3".`,
			InnerField: "inbound_call_recording_format",
		},
	},
	"cnam-listing": {
		&requestflag.InnerFlag[*string]{
			Name:       "cnam-listing.cnam-listing-details",
			InnerField: "cnam_listing_details",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "cnam-listing.cnam-listing-enabled",
			InnerField: "cnam_listing_enabled",
		},
	},
	"inbound": {
		&requestflag.InnerFlag[*string]{
			Name:       "inbound.interception-app-id",
			Usage:      "The ID of the CallControl or TeXML Application that will intercept inbound calls.",
			InnerField: "interception_app_id",
		},
	},
	"outbound": {
		&requestflag.InnerFlag[*string]{
			Name:       "outbound.interception-app-id",
			Usage:      "The ID of the CallControl or TeXML Application that will intercept outbound calls.",
			InnerField: "interception_app_id",
		},
	},
})

var mobilePhoneNumbersList = cli.Command{
	Name:        "list",
	Usage:       "Retrieve a paginated list of mobile phone numbers on your account.",
	Description: "Retrieve a paginated list of mobile phone numbers on your account.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "The page number to load",
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "The size of the page",
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleMobilePhoneNumbersList,
	HideHelpCommand: true,
}

func handleMobilePhoneNumbersRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.MobilePhoneNumbers.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "mobile-phone-numbers retrieve",
		Transform:      transform,
	})
}

func handleMobilePhoneNumbersUpdate(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.MobilePhoneNumberUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MobilePhoneNumbers.Update(
		ctx,
		cmd.Value("id").(string),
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
		Title:          "mobile-phone-numbers update",
		Transform:      transform,
	})
}

func handleMobilePhoneNumbersList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MobilePhoneNumberListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.MobilePhoneNumbers.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "mobile-phone-numbers list",
			Transform:      transform,
		})
	} else {
		iter := client.MobilePhoneNumbers.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "mobile-phone-numbers list",
			Transform:      transform,
		})
	}
}
