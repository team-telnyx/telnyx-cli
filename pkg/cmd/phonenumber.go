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

var phoneNumbersRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the detailed configuration and current state of the phone number\nidentified by `id`.",
	Description: "Returns the detailed configuration and current state of the phone number\nidentified by `id`.\n\n### Get this number's emergency address\n\nIf `emergency_address_id` is set, use it with\n`GET /v2/addresses/{emergency_address_id}` to retrieve the address. The response\nalso includes `emergency_enabled` and `emergency_status`.\n\nSee\n[Retrieve an address](https://developers.telnyx.com/api-reference/addresses/retrieve-an-address).",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handlePhoneNumbersRetrieve,
	HideHelpCommand: true,
}

var phoneNumbersUpdate = cli.Command{
	Name:        "update",
	Usage:       "Updates the configurable settings of the specified phone number. The response\ncontains the complete updated phone-number representation.",
	Description: "Updates the configurable settings of the specified phone number. The response\ncontains the complete updated phone-number representation.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "phone-number-id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "billing-group-id",
			Usage:    "Identifies the billing group associated with the phone number.",
			BodyPath: "billing_group_id",
		},
		&requestflag.Flag[string]{
			Name:     "connection-id",
			Usage:    "Identifies the connection associated with the phone number.",
			BodyPath: "connection_id",
		},
		&requestflag.Flag[string]{
			Name:     "customer-reference",
			Usage:    "A customer reference string for customer look ups.",
			BodyPath: "customer_reference",
		},
		&requestflag.Flag[bool]{
			Name:     "deletion-lock-enabled",
			Usage:    "Enables deletion lock for the phone number. The lock can be disabled by setting this field to false through PATCH /phone_numbers/{id}.",
			Default:  false,
			BodyPath: "deletion_lock_enabled",
		},
		&requestflag.Flag[string]{
			Name:     "external-pin",
			Usage:    "If someone attempts to port your phone number away from Telnyx and your phone number has an external PIN set, we will attempt to verify that you provided the correct external PIN to the winning carrier. Note that not all carriers cooperate with this security mechanism.",
			BodyPath: "external_pin",
		},
		&requestflag.Flag[bool]{
			Name:     "hd-voice-enabled",
			Usage:    "Indicates whether HD voice is enabled for this number.",
			BodyPath: "hd_voice_enabled",
		},
		&requestflag.Flag[string]{
			Name:     "noise-suppression",
			Usage:    "Direction in which noise suppression is applied, or disabled.",
			Default:  "disabled",
			BodyPath: "noise_suppression",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "A list of user-assigned tags to help organize phone numbers.",
			BodyPath: "tags",
		},
	},
	Action:          handlePhoneNumbersUpdate,
	HideHelpCommand: true,
}

var phoneNumbersList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "Returns phone numbers associated with the account. Results support pagination,\nsorting, and filters for number attributes, status, source, connections, billing\ngroups, emergency addresses, tags, and customer references.",
	Description: "Returns phone numbers associated with the account. Results support pagination,\nsorting, and filters for number attributes, status, source, connections, billing\ngroups, emergency addresses, tags, and customer references.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Originally: filter[tag], filter[phone_number], filter[status], filter[country_iso_alpha2], filter[connection_id], filter[voice.connection_name], filter[voice.usage_payment_method], filter[billing_group_id], filter[emergency_address_id], filter[customer_reference], filter[number_type], filter[source]",
			QueryPath: "filter",
		},
		&requestflag.Flag[string]{
			Name:      "handle-messaging-profile-error",
			Usage:     "Although it is an infrequent occurrence, due to the highly distributed nature of the Telnyx platform, it is possible that there will be an issue when loading in Messaging Profile information. As such, when this parameter is set to `true` and an error in fetching this information occurs, messaging profile related fields will be omitted in the response and an error message will be included instead of returning a 503 error.",
			Default:   "false",
			QueryPath: "handle_messaging_profile_error",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			QueryPath: "page[size]",
		},
		&requestflag.Flag[string]{
			Name:      "sort",
			Usage:     "Specifies the sort order for results. If not given, results are sorted by created_at in descending order.",
			QueryPath: "sort",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handlePhoneNumbersList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[string]{
			Name:       "filter.all-numbers",
			Usage:      "This parameter has no effect. It does not include deleted or ported-out numbers.",
			InnerField: "all_numbers",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.billing-group-id",
			Usage:      "Filter by the billing_group_id associated with phone numbers. To filter to only phone numbers that have no billing group associated them, set the value of this filter to the string 'null'.",
			InnerField: "billing_group_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.bundle-id",
			Usage:      "Filter by the bundle the phone number is assigned to.",
			InnerField: "bundle_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.connection-id",
			Usage:      "Filter by connection_id.",
			InnerField: "connection_id",
		},
		&requestflag.InnerFlag[any]{
			Name:       "filter.country-iso-alpha2",
			Usage:      "Filter by phone number country ISO alpha-2 code. Can be a single value or an array of values.",
			InnerField: "country_iso_alpha2",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.customer-reference",
			Usage:      "Filter numbers via the customer_reference set.",
			InnerField: "customer_reference",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.emergency-address-id",
			Usage:      "Filter by the emergency_address_id associated with phone numbers. To filter only phone numbers that have no emergency address associated with them, set the value of this filter to the string 'null'.",
			InnerField: "emergency_address_id",
		},
		&requestflag.InnerFlag[any]{
			Name:       "filter.emergency-status",
			Usage:      "Filter by emergency status using a scalar value (filter[emergency_status]) or nested equality (filter[emergency_status][eq]).",
			InnerField: "emergency_status",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.has-bundle",
			Usage:      `If "true", return only numbers assigned to a bundle. If "false", only numbers without a bundle.`,
			InnerField: "has_bundle",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.inbound-call-interception-enabled",
			Usage:      `If "true", return only numbers with inbound call interception configured. If "false", only numbers without.`,
			InnerField: "inbound.call_interception_enabled",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.inbound-interception-app-id",
			Usage:      "Filter by the ID of the inbound interception application.",
			InnerField: "inbound.interception_app_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.inbound-interception-app-name",
			Usage:      "Filter by the name of the inbound interception application.",
			InnerField: "inbound.interception_app_name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.mobile-voice-enabled",
			Usage:      `If "true", return only numbers with mobile voice enabled.`,
			InnerField: "mobile_voice_enabled",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.no-connection-or-forward-only",
			Usage:      `If "true", return only numbers with no connection set or a connection that only forwards. Cannot be used with connection filters.`,
			InnerField: "no_connection_or_forward_only",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.number-type",
			Usage:      "Filter phone numbers by phone number type.",
			InnerField: "number_type",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.outbound-call-interception-enabled",
			Usage:      `If "true", return only numbers with outbound call interception configured. If "false", only numbers without.`,
			InnerField: "outbound.call_interception_enabled",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.outbound-interception-app-id",
			Usage:      "Filter by the ID of the outbound interception application.",
			InnerField: "outbound.interception_app_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.outbound-interception-app-name",
			Usage:      "Filter by the name of the outbound interception application.",
			InnerField: "outbound.interception_app_name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.phone-number",
			Usage:      "Filter by phone number. Requires at least three digits.\n             Non-numerical characters will result in no values being returned.",
			InnerField: "phone_number",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.source",
			Usage:      "Filter phone numbers by their source. Use 'ported' for numbers ported from other carriers, or 'purchased' for numbers bought directly from Telnyx.",
			InnerField: "source",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.status",
			Usage:      "Filter by phone number status.",
			InnerField: "status",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.tag",
			Usage:      "Filter by phone number tags.",
			InnerField: "tag",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.toll-free",
			Usage:      `If present, filter to numbers that are ("true") or are not ("false") toll-free.`,
			InnerField: "toll_free",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.voice-connection-name",
			Usage:      "Filter by voice connection name pattern matching.",
			InnerField: "voice.connection_name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.voice-usage-payment-method",
			Usage:      "Filter by usage_payment_method.",
			InnerField: "voice.usage_payment_method",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.without-tags",
			Usage:      "When true, returns numbers with no tags. When false, no tag filtering is applied.",
			InnerField: "without_tags",
		},
	},
})

var phoneNumbersDelete = cli.Command{
	Name:        "delete",
	Usage:       "Deletes the specified phone number from the account. The response contains the\nphone number's final deleted representation.",
	Description: "Deletes the specified phone number from the account. The response contains the\nphone number's final deleted representation.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handlePhoneNumbersDelete,
	HideHelpCommand: true,
}

var phoneNumbersSlimList = requestflag.WithInnerFlags(cli.Command{
	Name:        "slim-list",
	Usage:       "List phone numbers, This endpoint is a lighter version of the /phone_numbers\nendpoint having higher performance and rate limit.",
	Description: "List phone numbers, This endpoint is a lighter version of the /phone_numbers\nendpoint having higher performance and rate limit.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Originally: filter[tag], filter[phone_number], filter[status], filter[country_iso_alpha2], filter[connection_id], filter[voice.connection_name], filter[voice.usage_payment_method], filter[billing_group_id], filter[emergency_address_id], filter[customer_reference], filter[number_type], filter[source]",
			QueryPath: "filter",
		},
		&requestflag.Flag[bool]{
			Name:      "include-connection",
			Usage:     "Include the connection associated with the phone number.",
			Default:   false,
			QueryPath: "include_connection",
		},
		&requestflag.Flag[bool]{
			Name:      "include-tags",
			Usage:     "Include the tags associated with the phone number.",
			Default:   false,
			QueryPath: "include_tags",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			QueryPath: "page[size]",
		},
		&requestflag.Flag[string]{
			Name:      "sort",
			Usage:     "Specifies the sort order for results. If not given, results are sorted by created_at in descending order.",
			QueryPath: "sort",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handlePhoneNumbersSlimList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[string]{
			Name:       "filter.all-numbers",
			Usage:      "This parameter has no effect. It does not include deleted or ported-out numbers.",
			InnerField: "all_numbers",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.billing-group-id",
			Usage:      "Filter by the billing_group_id associated with phone numbers. To filter to only phone numbers that have no billing group associated them, set the value of this filter to the string 'null'.",
			InnerField: "billing_group_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.bundle-id",
			Usage:      "Filter by the bundle the phone number is assigned to.",
			InnerField: "bundle_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.connection-id",
			Usage:      "Filter by connection_id.",
			InnerField: "connection_id",
		},
		&requestflag.InnerFlag[any]{
			Name:       "filter.country-iso-alpha2",
			Usage:      "Filter by phone number country ISO alpha-2 code. Can be a single value or an array of values.",
			InnerField: "country_iso_alpha2",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.customer-reference",
			Usage:      "Filter numbers via the customer_reference set.",
			InnerField: "customer_reference",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.emergency-address-id",
			Usage:      "Filter by the emergency_address_id associated with phone numbers. To filter only phone numbers that have no emergency address associated with them, set the value of this filter to the string 'null'.",
			InnerField: "emergency_address_id",
		},
		&requestflag.InnerFlag[any]{
			Name:       "filter.emergency-status",
			Usage:      "Filter by emergency status using a scalar value (filter[emergency_status]) or nested equality (filter[emergency_status][eq]).",
			InnerField: "emergency_status",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.has-bundle",
			Usage:      `If "true", return only numbers assigned to a bundle. If "false", only numbers without a bundle.`,
			InnerField: "has_bundle",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.inbound-call-interception-enabled",
			Usage:      `If "true", return only numbers with inbound call interception configured. If "false", only numbers without.`,
			InnerField: "inbound.call_interception_enabled",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.inbound-interception-app-id",
			Usage:      "Filter by the ID of the inbound interception application.",
			InnerField: "inbound.interception_app_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.inbound-interception-app-name",
			Usage:      "Filter by the name of the inbound interception application.",
			InnerField: "inbound.interception_app_name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.mobile-voice-enabled",
			Usage:      `If "true", return only numbers with mobile voice enabled.`,
			InnerField: "mobile_voice_enabled",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.no-connection-or-forward-only",
			Usage:      `If "true", return only numbers with no connection set or a connection that only forwards. Cannot be used with connection filters.`,
			InnerField: "no_connection_or_forward_only",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.number-type",
			Usage:      "Filter phone numbers by phone number type.",
			InnerField: "number_type",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.outbound-call-interception-enabled",
			Usage:      `If "true", return only numbers with outbound call interception configured. If "false", only numbers without.`,
			InnerField: "outbound.call_interception_enabled",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.outbound-interception-app-id",
			Usage:      "Filter by the ID of the outbound interception application.",
			InnerField: "outbound.interception_app_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.outbound-interception-app-name",
			Usage:      "Filter by the name of the outbound interception application.",
			InnerField: "outbound.interception_app_name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.phone-number",
			Usage:      "Filter by phone number. Requires at least three digits.\n             Non-numerical characters will result in no values being returned.",
			InnerField: "phone_number",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.source",
			Usage:      "Filter phone numbers by their source. Use 'ported' for numbers ported from other carriers, or 'purchased' for numbers bought directly from Telnyx.",
			InnerField: "source",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.status",
			Usage:      "Filter by phone number status.",
			InnerField: "status",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.tag",
			Usage:      "Filter by phone number tags. (This requires the include_tags param)",
			InnerField: "tag",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.voice-connection-name",
			Usage:      "Filter by voice connection name pattern matching (requires include_connection param).",
			InnerField: "voice.connection_name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.voice-usage-payment-method",
			Usage:      "Filter by usage_payment_method.",
			InnerField: "voice.usage_payment_method",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.without-tags",
			Usage:      "When true, returns numbers with no tags. When false, no tag filtering is applied.",
			InnerField: "without_tags",
		},
	},
})

func handlePhoneNumbersRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.PhoneNumbers.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "phone-numbers retrieve",
		Transform:      transform,
	})
}

func handlePhoneNumbersUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("phone-number-id") && len(unusedArgs) > 0 {
		cmd.Set("phone-number-id", unusedArgs[0])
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

	params := telnyx.PhoneNumberUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.PhoneNumbers.Update(
		ctx,
		cmd.Value("phone-number-id").(string),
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
		Title:          "phone-numbers update",
		Transform:      transform,
	})
}

func handlePhoneNumbersList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.PhoneNumberListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.PhoneNumbers.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "phone-numbers list",
			Transform:      transform,
		})
	} else {
		iter := client.PhoneNumbers.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "phone-numbers list",
			Transform:      transform,
		})
	}
}

func handlePhoneNumbersDelete(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.PhoneNumbers.Delete(ctx, cmd.Value("id").(string), options...)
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
		Title:          "phone-numbers delete",
		Transform:      transform,
	})
}

func handlePhoneNumbersSlimList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.PhoneNumberSlimListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.PhoneNumbers.SlimList(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "phone-numbers slim-list",
			Transform:      transform,
		})
	} else {
		iter := client.PhoneNumbers.SlimListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "phone-numbers slim-list",
			Transform:      transform,
		})
	}
}
