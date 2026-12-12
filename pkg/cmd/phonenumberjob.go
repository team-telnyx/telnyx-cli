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

var phoneNumbersJobsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the status and details of the phone-number background job identified by\n`id`.",
	Description: "Returns the status and details of the phone-number background job identified by\n`id`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handlePhoneNumbersJobsRetrieve,
	HideHelpCommand: true,
}

var phoneNumbersJobsList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "Returns background jobs that operate on phone numbers. Filter by job type,\ntarget phone numbers, job status, or creation-time customer reference, and sort\nby creation time. Multiple phone-number or status values use OR semantics within\nthat filter; different filter categories use AND semantics. Results include\npagination metadata.",
	Description: "Returns background jobs that operate on phone numbers. Filter by job type,\ntarget phone numbers, job status, or creation-time customer reference, and sort\nby creation time. Multiple phone-number or status values use OR semantics within\nthat filter; different filter categories use AND semantics. Results include\npagination metadata.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Originally: filter[type], filter[phone_number], filter[phone_number][], filter[status][], filter[customer_reference]",
			QueryPath: "filter",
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
	Action:          handlePhoneNumbersJobsList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[string]{
			Name:       "filter.customer-reference",
			Usage:      "Exact, case-sensitive match for the customer reference supplied when the job was created. Only jobs created within the last 90 days are returned, including for accounts otherwise exempt from job retention limits. Searches the stored job reference, not the current reference on a phone number. Multiple jobs may share a reference. Combines with the other filters and account ownership. Supply a single non-blank string of up to 250 characters, without null characters, using `filter[customer_reference]=yourcustomerrefhere`. Whitespace is preserved; blank strings, arrays, and objects return HTTP 422. An invalid filter value returns HTTP 422. The literal string `null` is matched as text.",
			InnerField: "customer_reference",
		},
		&requestflag.InnerFlag[any]{
			Name:       "filter.phone-number",
			Usage:      "Returns jobs that targeted any of the supplied account-owned phone numbers. Values beginning with `+` must contain 1 to 20 digits after the plus sign. The 10-value limit is enforced before duplicate values are removed. Unmatched or non-account-owned identifiers return an empty result. Phone-number filtering must be enabled for the account.",
			InnerField: "phone_number",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "filter.status",
			Usage:      "Returns jobs with any of the supplied statuses. Use repeated `filter[status][]` parameters; scalar and comma-separated status values are not accepted.",
			InnerField: "status",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.type",
			Usage:      "Identifies the type of the background job.",
			InnerField: "type",
		},
	},
})

var phoneNumbersJobsDeleteBatch = cli.Command{
	Name:        "delete-batch",
	Usage:       "Creates a new background job to delete a batch of numbers. At most one thousand\nnumbers can be updated per API call.",
	Description: "Creates a new background job to delete a batch of numbers. At most one thousand\nnumbers can be updated per API call.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]string]{
			Name:     "phone-number",
			Required: true,
			BodyPath: "phone_numbers",
		},
	},
	Action:          handlePhoneNumbersJobsDeleteBatch,
	HideHelpCommand: true,
}

var phoneNumbersJobsUpdateBatch = requestflag.WithInnerFlags(cli.Command{
	Name:        "update-batch",
	Usage:       "Creates a new background job to update a batch of numbers. At most one thousand\nnumbers can be updated per API call. At least one of the updateable fields must\nbe submitted. IMPORTANT: You must either specify filters (using the filter\nparameters) or specific phone numbers (using the phone_numbers parameter in the\nrequest body). If you specify filters, ALL phone numbers that match the given\nfilters (up to 1000 at a time) will be updated. If you want to update only\nspecific numbers, you must use the phone_numbers parameter in the request body.\nWhen using the phone_numbers parameter, ensure you follow the correct format as\nshown in the example (either phone number IDs or phone numbers in E164 format).",
	Description: "Creates a new background job to update a batch of numbers. At most one thousand\nnumbers can be updated per API call. At least one of the updateable fields must\nbe submitted. IMPORTANT: You must either specify filters (using the filter\nparameters) or specific phone numbers (using the phone_numbers parameter in the\nrequest body). If you specify filters, ALL phone numbers that match the given\nfilters (up to 1000 at a time) will be updated. If you want to update only\nspecific numbers, you must use the phone_numbers parameter in the request body.\nWhen using the phone_numbers parameter, ensure you follow the correct format as\nshown in the example (either phone number IDs or phone numbers in E164 format).",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]string]{
			Name:     "phone-number",
			Usage:    "Array of phone number ids and/or phone numbers in E164 format to update. This parameter is required if no filter parameters are provided. If you want to update specific numbers rather than all numbers matching a filter, you must use this parameter. Each item must be either a valid phone number ID or a phone number in E164 format (e.g., '+13127367254').",
			Required: true,
			BodyPath: "phone_numbers",
		},
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Originally: filter[has_bundle], filter[tag], filter[connection_id], filter[phone_number], filter[status], filter[voice.connection_name], filter[voice.usage_payment_method], filter[billing_group_id], filter[emergency_address_id], filter[customer_reference]",
			QueryPath: "filter",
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
			Usage:    "Sets the customer reference on the selected phone numbers and retains the supplied value on the job. Recover the job without its ID using GET /phone_numbers/jobs with filter[customer_reference] within 90 days of job creation. This body field updates the numbers; the separate filter[customer_reference] query parameter selects numbers by their current reference.",
			BodyPath: "customer_reference",
		},
		&requestflag.Flag[bool]{
			Name:     "deletion-lock-enabled",
			Usage:    "Indicates whether to enable or disable the deletion lock on each phone number. When enabled, this prevents the phone number from being deleted via the API or Telnyx portal.",
			BodyPath: "deletion_lock_enabled",
		},
		&requestflag.Flag[string]{
			Name:     "external-pin",
			Usage:    "If someone attempts to port your phone number away from Telnyx and your phone number has an external PIN set, we will attempt to verify that you provided the correct external PIN to the winning carrier. Note that not all carriers cooperate with this security mechanism.",
			BodyPath: "external_pin",
		},
		&requestflag.Flag[bool]{
			Name:     "hd-voice-enabled",
			Usage:    "Indicates whether to enable or disable HD Voice on each phone number. HD Voice is a paid feature and may not be available for all phone numbers, more details about it can be found in the Telnyx support documentation.",
			BodyPath: "hd_voice_enabled",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "A list of user-assigned tags to help organize phone numbers.",
			BodyPath: "tags",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "voice",
			BodyPath: "voice",
		},
	},
	Action:          handlePhoneNumbersJobsUpdateBatch,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[string]{
			Name:       "filter.billing-group-id",
			Usage:      "Filter by the billing_group_id associated with phone numbers. To filter to only phone numbers that have no billing group associated them, set the value of this filter to the string 'null'.",
			InnerField: "billing_group_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.connection-id",
			Usage:      "Filter by connection_id.",
			InnerField: "connection_id",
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
		&requestflag.InnerFlag[string]{
			Name:       "filter.has-bundle",
			Usage:      "Filter by phone number that have bundles.",
			InnerField: "has_bundle",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.phone-number",
			Usage:      "Filter by phone number. Requires at least three digits.\n             Non-numerical characters will result in no values being returned.",
			InnerField: "phone_number",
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
	},
	"voice": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "voice.call-forwarding",
			Usage:      "The call forwarding settings for a phone number.",
			InnerField: "call_forwarding",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "voice.call-recording",
			Usage:      "The call recording settings for a phone number.",
			InnerField: "call_recording",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "voice.caller-id-name-enabled",
			Usage:      "Enables inbound caller name lookup for calls to this phone number. Turning lookup off retains the saved lookup tier.",
			InnerField: "caller_id_name_enabled",
		},
		&requestflag.InnerFlag[string]{
			Name:       "voice.caller-id-name-lookup-tier",
			Usage:      "The inbound caller name lookup tier. The initial tier is `standard`. This setting applies when `caller_id_name_enabled` is true. Omit this field to keep the saved tier.",
			InnerField: "caller_id_name_lookup_tier",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "voice.cnam-listing",
			Usage:      "The CNAM listing settings for a phone number. See the [Caller ID & CNAM guide](https://developers.telnyx.com/docs/numbers/phone-numbers/caller-id-cnam) for setup steps and coverage details.",
			InnerField: "cnam_listing",
		},
		&requestflag.InnerFlag[string]{
			Name:       "voice.inbound-call-screening",
			Usage:      "The inbound_call_screening setting is a phone number configuration option variable that allows users to configure their settings to block or flag fraudulent calls. It can be set to disabled, reject_calls, or flag_calls. This feature has an additional per-number monthly cost associated with it.",
			InnerField: "inbound_call_screening",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "voice.media-features",
			Usage:      "The media features settings for a phone number.",
			InnerField: "media_features",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "voice.tech-prefix-enabled",
			Usage:      "Controls whether a tech prefix is enabled for this phone number.",
			InnerField: "tech_prefix_enabled",
		},
		&requestflag.InnerFlag[string]{
			Name:       "voice.translated-number",
			Usage:      "This field allows you to rewrite the destination number of an inbound call before the call is routed to you. The value of this field may be any alphanumeric value, and the value will replace the number originally dialed.",
			InnerField: "translated_number",
		},
		&requestflag.InnerFlag[string]{
			Name:       "voice.usage-payment-method",
			Usage:      "Controls whether a number is billed per minute or uses your concurrent channels.",
			InnerField: "usage_payment_method",
		},
	},
})

var phoneNumbersJobsUpdateEmergencySettingsBatch = cli.Command{
	Name:        "update-emergency-settings-batch",
	Usage:       "Creates a background job to update the emergency settings of a collection of\nphone numbers. At most one thousand numbers can be updated per API call.",
	Description: "Creates a background job to update the emergency settings of a collection of\nphone numbers. At most one thousand numbers can be updated per API call.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[bool]{
			Name:     "emergency-enabled",
			Usage:    "Indicates whether to enable or disable emergency services on the numbers.",
			Required: true,
			BodyPath: "emergency_enabled",
		},
		&requestflag.Flag[[]string]{
			Name:     "phone-number",
			Required: true,
			BodyPath: "phone_numbers",
		},
		&requestflag.Flag[*string]{
			Name:     "emergency-address-id",
			Usage:    "Identifies the address to be used with emergency services. Required if emergency_enabled is true, must be null or omitted if emergency_enabled is false.",
			BodyPath: "emergency_address_id",
		},
	},
	Action:          handlePhoneNumbersJobsUpdateEmergencySettingsBatch,
	HideHelpCommand: true,
}

func handlePhoneNumbersJobsRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.PhoneNumbers.Jobs.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "phone-numbers:jobs retrieve",
		Transform:      transform,
	})
}

func handlePhoneNumbersJobsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.PhoneNumberJobListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.PhoneNumbers.Jobs.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "phone-numbers:jobs list",
			Transform:      transform,
		})
	} else {
		iter := client.PhoneNumbers.Jobs.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "phone-numbers:jobs list",
			Transform:      transform,
		})
	}
}

func handlePhoneNumbersJobsDeleteBatch(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.PhoneNumberJobDeleteBatchParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.PhoneNumbers.Jobs.DeleteBatch(ctx, params, options...)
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
		Title:          "phone-numbers:jobs delete-batch",
		Transform:      transform,
	})
}

func handlePhoneNumbersJobsUpdateBatch(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.PhoneNumberJobUpdateBatchParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.PhoneNumbers.Jobs.UpdateBatch(ctx, params, options...)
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
		Title:          "phone-numbers:jobs update-batch",
		Transform:      transform,
	})
}

func handlePhoneNumbersJobsUpdateEmergencySettingsBatch(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.PhoneNumberJobUpdateEmergencySettingsBatchParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.PhoneNumbers.Jobs.UpdateEmergencySettingsBatch(ctx, params, options...)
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
		Title:          "phone-numbers:jobs update-emergency-settings-batch",
		Transform:      transform,
	})
}
