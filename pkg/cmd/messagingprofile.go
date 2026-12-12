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

var messagingProfilesCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Creates a messaging profile that controls outbound sender selection, webhook\ndelivery, and inbound message handling for associated numbers and short codes.",
	Description: "Creates a messaging profile that controls outbound sender selection, webhook\ndelivery, and inbound message handling for associated numbers and short codes.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "A user friendly name for the messaging profile.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[[]string]{
			Name:     "whitelisted-destination",
			Usage:    "Destinations to which the messaging profile is allowed to send. The elements in the list must be valid ISO 3166-1 alpha-2 country codes. If set to `[\"*\"]` all destinations will be allowed.",
			Required: true,
			BodyPath: "whitelisted_destinations",
		},
		&requestflag.Flag[*string]{
			Name:     "ai-assistant-id",
			Usage:    "The AI assistant ID to associate with this messaging profile.",
			BodyPath: "ai_assistant_id",
		},
		&requestflag.Flag[*string]{
			Name:     "alpha-sender",
			Usage:    "The alphanumeric sender ID to use when sending to destinations that require an alphanumeric sender ID.",
			BodyPath: "alpha_sender",
		},
		&requestflag.Flag[string]{
			Name:     "daily-spend-limit",
			Usage:    "The maximum amount of money (in USD) that can be spent by this profile before midnight UTC.",
			BodyPath: "daily_spend_limit",
		},
		&requestflag.Flag[bool]{
			Name:     "daily-spend-limit-enabled",
			Usage:    "Whether to enforce the value configured by `daily_spend_limit`.",
			BodyPath: "daily_spend_limit_enabled",
		},
		&requestflag.Flag[bool]{
			Name:     "enabled",
			Usage:    "Specifies whether the messaging profile is enabled or not.",
			Default:  true,
			BodyPath: "enabled",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "features",
			Usage:    "Telnyx product features the messaging customer can enable on the messaging profile. Keys map to individual feature flags; unknown keys are accepted and preserved for forward compatibility with rolling deployments.",
			BodyPath: "features",
		},
		&requestflag.Flag[*string]{
			Name:     "health-webhook-url",
			Usage:    "A URL to receive health check webhooks for numbers in this profile.",
			BodyPath: "health_webhook_url",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "mm7-metadata",
			Usage:    "MM7 settings for inbound messages",
			BodyPath: "mm7_metadata",
		},
		&requestflag.Flag[bool]{
			Name:     "mms-fall-back-to-sms",
			Usage:    "enables SMS fallback for MMS messages.",
			Default:  false,
			BodyPath: "mms_fall_back_to_sms",
		},
		&requestflag.Flag[bool]{
			Name:     "mms-transcoding",
			Usage:    "enables automated resizing of MMS media.",
			Default:  false,
			BodyPath: "mms_transcoding",
		},
		&requestflag.Flag[bool]{
			Name:     "mobile-only",
			Usage:    "Send messages only to mobile phone numbers.",
			Default:  false,
			BodyPath: "mobile_only",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "number-pool-settings",
			Usage:    "Number Pool allows you to send messages from a pool of numbers of different types, assigning\nweights to each type. The pool consists of all the long code and toll free numbers\nassigned to the messaging profile.\n\nTo disable this feature, set the object field to `null`.\n",
			BodyPath: "number_pool_settings",
		},
		&requestflag.Flag[bool]{
			Name:     "redaction-enabled",
			Usage:    "Enables message content redaction for allowlisted organizations. Contact support to enable access. For organizations not on the allowlist, creation uses redaction_enabled=false and redaction_level=2.",
			Default:  false,
			BodyPath: "redaction_enabled",
		},
		&requestflag.Flag[int64]{
			Name:     "redaction-level",
			Usage:    "Applies when redaction_enabled is true. Level 1 redacts message records and reporting, but not inbound webhook payloads. Level 2 (default) also redacts message body, media, and source phone number in inbound webhook payloads. Available only to allowlisted organizations. For organizations not on the allowlist, creation uses redaction_enabled=false and redaction_level=2.",
			Default:  2,
			BodyPath: "redaction_level",
		},
		&requestflag.Flag[*string]{
			Name:     "resource-group-id",
			Usage:    "The resource group ID to associate with this messaging profile.",
			BodyPath: "resource_group_id",
		},
		&requestflag.Flag[bool]{
			Name:     "smart-encoding",
			Usage:    "Enables automatic character encoding optimization for SMS messages. When enabled, the system automatically selects the most efficient encoding (GSM-7 or UCS-2) based on message content to maximize character limits and minimize costs.",
			Default:  false,
			BodyPath: "smart_encoding",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "url-shortener-settings",
			Usage:    "The URL shortener feature allows automatic replacement of URLs that were generated using\na public URL shortener service. Some examples include bit.do, bit.ly, goo.gl, ht.ly,\nis.gd, ow.ly, rebrand.ly, t.co, tiny.cc, and tinyurl.com. Such URLs are replaced with\nwith links generated by Telnyx. The use of custom links can improve branding and message\ndeliverability.\n\nTo disable this feature, set the object field to `null`.\n",
			BodyPath: "url_shortener_settings",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-api-version",
			Usage:    "Determines which webhook format will be used, Telnyx API v1, v2, or a legacy 2010-04-01 format.",
			Default:  "2",
			BodyPath: "webhook_api_version",
		},
		&requestflag.Flag[*string]{
			Name:     "webhook-failover-url",
			Usage:    "The failover URL where webhooks related to this messaging profile will be sent if sending to the primary URL fails.",
			Default:  requestflag.Ptr[string](""),
			BodyPath: "webhook_failover_url",
		},
		&requestflag.Flag[*string]{
			Name:     "webhook-url",
			Usage:    "The URL where webhooks related to this messaging profile will be sent.",
			Default:  requestflag.Ptr[string](""),
			BodyPath: "webhook_url",
		},
	},
	Action:          handleMessagingProfilesCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"features": {
		&requestflag.InnerFlag[bool]{
			Name:       "features.ai-opt-out-detection-enabled",
			Usage:      "Enables AI detection of inbound opt-out messages that do not follow the standard STOP/UNSTOP/HELP opt-out keyword pattern. When enabled, the messaging platform applies an AI model to identify non-standard opt-out requests (e.g. natural-language phrases) and treats them as opt-outs.",
			InnerField: "ai_opt_out_detection_enabled",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "features.auto-chunk-long-messages",
			Usage:      "Enables server-side chunking of outbound SMS. When enabled, an outbound message that exceeds the maximum number of segments allowed for its destination (10 segments by default; some aggregators accept up to 25) is automatically split into multiple child messages, each within the segment limit, and sent sequentially in order. Splitting is encoding-aware: GSM-7 bodies split at 153-character boundaries and UCS-2 bodies at 134-byte (67-character) boundaries. When disabled (the default), messages exceeding the segment limit are rejected with an error.",
			InnerField: "auto_chunk_long_messages",
		},
	},
	"mm7-metadata": {
		&requestflag.InnerFlag[string]{
			Name:       "mm7-metadata.mm7-failover-webhook-url",
			Usage:      "Failover webhook URL to receive inbound MM7 traffic",
			InnerField: "mm7_failover_webhook_url",
		},
		&requestflag.InnerFlag[string]{
			Name:       "mm7-metadata.mm7-webhook-url",
			Usage:      "Webhook URL to receive inbound MM7 traffic",
			InnerField: "mm7_webhook_url",
		},
	},
	"number-pool-settings": {
		&requestflag.InnerFlag[float64]{
			Name:       "number-pool-settings.long-code-weight",
			Usage:      "Defines the probability weight for a Long Code number to be selected when sending a message.\nThe higher the weight the higher the probability. The sum of the weights for all number types\ndoes not necessarily need to add to 100.  Weight must be a non-negative number, and when equal\nto zero it will remove the number type from the pool.\n",
			InnerField: "long_code_weight",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "number-pool-settings.skip-unhealthy",
			Usage:      "If set to true all unhealthy numbers will be automatically excluded from the pool.\nHealth metrics per number are calculated on a regular basis, taking into account the deliverability\nrate and the amount of messages marked as spam by upstream carriers.\nNumbers with a deliverability rate below 25% or spam ratio over 75% will be considered unhealthy.\n",
			InnerField: "skip_unhealthy",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "number-pool-settings.toll-free-weight",
			Usage:      "Defines the probability weight for a Toll Free number to be selected when sending a message.\nThe higher the weight the higher the probability. The sum of the weights for all number types\ndoes not necessarily need to add to 100. Weight must be a non-negative number, and when equal\nto zero it will remove the number type from the pool.\n",
			InnerField: "toll_free_weight",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "number-pool-settings.geomatch",
			Usage:      "If set to true, Number Pool will try to choose a sending number with the same area code as the destination\nnumber. If there are no such numbers available, a nunber with a different area code will be chosen. Currently\nonly NANP numbers are supported.\n",
			InnerField: "geomatch",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "number-pool-settings.sticky-sender",
			Usage:      "If set to true, Number Pool will try to choose the same sending number for all messages to a particular\nrecipient. If the sending number becomes unhealthy and `skip_unhealthy` is set to true, a new\nnumber will be chosen.\n",
			InnerField: "sticky_sender",
		},
	},
	"url-shortener-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "url-shortener-settings.domain",
			Usage:      "One of the domains provided by the Telnyx URL shortener service.\n",
			InnerField: "domain",
		},
		&requestflag.InnerFlag[string]{
			Name:       "url-shortener-settings.prefix",
			Usage:      "Optional prefix that can be used to identify your brand, and will appear in the Telnyx generated URLs after the domain name.\n",
			InnerField: "prefix",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "url-shortener-settings.prevent-additional-segments",
			Usage:      "When true, preserves the original message body if URL replacement would increase the number of SMS message parts (segments).",
			InnerField: "prevent_additional_segments",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "url-shortener-settings.replace-blacklist-only",
			Usage:      "Use the link replacement tool only for links that are specifically blacklisted by Telnyx.\n",
			InnerField: "replace_blacklist_only",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "url-shortener-settings.send-webhooks",
			Usage:      "Receive webhooks for when your replaced links are clicked. Webhooks are sent to the webhooks on the messaging profile.\n",
			InnerField: "send_webhooks",
		},
	},
})

var messagingProfilesRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the complete configuration of the specified messaging profile, including\nwebhook and sender-selection settings.",
	Description: "Returns the complete configuration of the specified messaging profile, including\nwebhook and sender-selection settings.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "messaging-profile-id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleMessagingProfilesRetrieve,
	HideHelpCommand: true,
}

var messagingProfilesUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:        "update",
	Usage:       "Updates the supplied settings on the specified messaging profile. Settings\nomitted from the request remain unchanged.",
	Description: "Updates the supplied settings on the specified messaging profile. Settings\nomitted from the request remain unchanged.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "messaging-profile-id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[*string]{
			Name:     "ai-assistant-id",
			Usage:    "The ID of the AI assistant associated with this messaging profile.",
			BodyPath: "ai_assistant_id",
		},
		&requestflag.Flag[*string]{
			Name:     "alpha-sender",
			Usage:    "The alphanumeric sender ID to use when sending to destinations that require an alphanumeric sender ID.",
			BodyPath: "alpha_sender",
		},
		&requestflag.Flag[string]{
			Name:     "daily-spend-limit",
			Usage:    "The maximum amount of money (in USD) that can be spent by this profile before midnight UTC.",
			BodyPath: "daily_spend_limit",
		},
		&requestflag.Flag[bool]{
			Name:     "daily-spend-limit-enabled",
			Usage:    "Whether to enforce the value configured by `daily_spend_limit`.",
			BodyPath: "daily_spend_limit_enabled",
		},
		&requestflag.Flag[bool]{
			Name:     "enabled",
			Usage:    "Specifies whether the messaging profile is enabled or not.",
			BodyPath: "enabled",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "features",
			Usage:    "Telnyx product features the messaging customer can enable on the messaging profile. Keys map to individual feature flags; unknown keys are accepted and preserved for forward compatibility with rolling deployments.",
			BodyPath: "features",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "mm7-metadata",
			Usage:    "MM7 settings for inbound messages",
			BodyPath: "mm7_metadata",
		},
		&requestflag.Flag[bool]{
			Name:     "mms-fall-back-to-sms",
			Usage:    "enables SMS fallback for MMS messages.",
			Default:  false,
			BodyPath: "mms_fall_back_to_sms",
		},
		&requestflag.Flag[bool]{
			Name:     "mms-transcoding",
			Usage:    "enables automated resizing of MMS media.",
			Default:  false,
			BodyPath: "mms_transcoding",
		},
		&requestflag.Flag[bool]{
			Name:     "mobile-only",
			Usage:    "Send messages only to mobile phone numbers.",
			Default:  false,
			BodyPath: "mobile_only",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "A user friendly name for the messaging profile.",
			BodyPath: "name",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "number-pool-settings",
			Usage:    "Number Pool allows you to send messages from a pool of numbers of different types, assigning\nweights to each type. The pool consists of all the long code and toll free numbers\nassigned to the messaging profile.\n\nTo disable this feature, set the object field to `null`.\n",
			BodyPath: "number_pool_settings",
		},
		&requestflag.Flag[bool]{
			Name:     "redaction-enabled",
			Usage:    "Enables message content redaction for allowlisted organizations. Contact support to enable access. Updates to these fields are ignored for organizations not on the allowlist.",
			Default:  false,
			BodyPath: "redaction_enabled",
		},
		&requestflag.Flag[int64]{
			Name:     "redaction-level",
			Usage:    "Applies when redaction_enabled is true. Level 1 redacts message records and reporting, but not inbound webhook payloads. Level 2 (default) also redacts message body, media, and source phone number in inbound webhook payloads. Available only to allowlisted organizations. Updates to these fields are ignored for organizations not on the allowlist.",
			Default:  2,
			BodyPath: "redaction_level",
		},
		&requestflag.Flag[bool]{
			Name:     "smart-encoding",
			Usage:    "Enables automatic character encoding optimization for SMS messages. When enabled, the system automatically selects the most efficient encoding (GSM-7 or UCS-2) based on message content to maximize character limits and minimize costs.",
			Default:  false,
			BodyPath: "smart_encoding",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "url-shortener-settings",
			Usage:    "The URL shortener feature allows automatic replacement of URLs that were generated using\na public URL shortener service. Some examples include bit.do, bit.ly, goo.gl, ht.ly,\nis.gd, ow.ly, rebrand.ly, t.co, tiny.cc, and tinyurl.com. Such URLs are replaced with\nwith links generated by Telnyx. The use of custom links can improve branding and message\ndeliverability.\n\nTo disable this feature, set the object field to `null`.\n",
			BodyPath: "url_shortener_settings",
		},
		&requestflag.Flag[string]{
			Name:     "v1-secret",
			Usage:    "Secret used to authenticate with v1 endpoints.",
			BodyPath: "v1_secret",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-api-version",
			Usage:    "Determines which webhook format will be used, Telnyx API v1, v2, or a legacy 2010-04-01 format.",
			BodyPath: "webhook_api_version",
		},
		&requestflag.Flag[*string]{
			Name:     "webhook-failover-url",
			Usage:    "The failover URL where webhooks related to this messaging profile will be sent if sending to the primary URL fails.",
			BodyPath: "webhook_failover_url",
		},
		&requestflag.Flag[*string]{
			Name:     "webhook-url",
			Usage:    "The URL where webhooks related to this messaging profile will be sent.",
			BodyPath: "webhook_url",
		},
		&requestflag.Flag[[]string]{
			Name:     "whitelisted-destination",
			Usage:    "Destinations to which the messaging profile is allowed to send. The elements in the list must be valid ISO 3166-1 alpha-2 country codes. If set to `[\"*\"]`, all destinations will be allowed.\n\nThis field is required if the messaging profile doesn't have it defined yet.",
			BodyPath: "whitelisted_destinations",
		},
	},
	Action:          handleMessagingProfilesUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"features": {
		&requestflag.InnerFlag[bool]{
			Name:       "features.ai-opt-out-detection-enabled",
			Usage:      "Enables AI detection of inbound opt-out messages that do not follow the standard STOP/UNSTOP/HELP opt-out keyword pattern. When enabled, the messaging platform applies an AI model to identify non-standard opt-out requests (e.g. natural-language phrases) and treats them as opt-outs.",
			InnerField: "ai_opt_out_detection_enabled",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "features.auto-chunk-long-messages",
			Usage:      "Enables server-side chunking of outbound SMS. When enabled, an outbound message that exceeds the maximum number of segments allowed for its destination (10 segments by default; some aggregators accept up to 25) is automatically split into multiple child messages, each within the segment limit, and sent sequentially in order. Splitting is encoding-aware: GSM-7 bodies split at 153-character boundaries and UCS-2 bodies at 134-byte (67-character) boundaries. When disabled (the default), messages exceeding the segment limit are rejected with an error.",
			InnerField: "auto_chunk_long_messages",
		},
	},
	"mm7-metadata": {
		&requestflag.InnerFlag[string]{
			Name:       "mm7-metadata.mm7-failover-webhook-url",
			Usage:      "Failover webhook URL to receive inbound MM7 traffic",
			InnerField: "mm7_failover_webhook_url",
		},
		&requestflag.InnerFlag[string]{
			Name:       "mm7-metadata.mm7-webhook-url",
			Usage:      "Webhook URL to receive inbound MM7 traffic",
			InnerField: "mm7_webhook_url",
		},
	},
	"number-pool-settings": {
		&requestflag.InnerFlag[float64]{
			Name:       "number-pool-settings.long-code-weight",
			Usage:      "Defines the probability weight for a Long Code number to be selected when sending a message.\nThe higher the weight the higher the probability. The sum of the weights for all number types\ndoes not necessarily need to add to 100.  Weight must be a non-negative number, and when equal\nto zero it will remove the number type from the pool.\n",
			InnerField: "long_code_weight",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "number-pool-settings.skip-unhealthy",
			Usage:      "If set to true all unhealthy numbers will be automatically excluded from the pool.\nHealth metrics per number are calculated on a regular basis, taking into account the deliverability\nrate and the amount of messages marked as spam by upstream carriers.\nNumbers with a deliverability rate below 25% or spam ratio over 75% will be considered unhealthy.\n",
			InnerField: "skip_unhealthy",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "number-pool-settings.toll-free-weight",
			Usage:      "Defines the probability weight for a Toll Free number to be selected when sending a message.\nThe higher the weight the higher the probability. The sum of the weights for all number types\ndoes not necessarily need to add to 100. Weight must be a non-negative number, and when equal\nto zero it will remove the number type from the pool.\n",
			InnerField: "toll_free_weight",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "number-pool-settings.geomatch",
			Usage:      "If set to true, Number Pool will try to choose a sending number with the same area code as the destination\nnumber. If there are no such numbers available, a nunber with a different area code will be chosen. Currently\nonly NANP numbers are supported.\n",
			InnerField: "geomatch",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "number-pool-settings.sticky-sender",
			Usage:      "If set to true, Number Pool will try to choose the same sending number for all messages to a particular\nrecipient. If the sending number becomes unhealthy and `skip_unhealthy` is set to true, a new\nnumber will be chosen.\n",
			InnerField: "sticky_sender",
		},
	},
	"url-shortener-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "url-shortener-settings.domain",
			Usage:      "One of the domains provided by the Telnyx URL shortener service.\n",
			InnerField: "domain",
		},
		&requestflag.InnerFlag[string]{
			Name:       "url-shortener-settings.prefix",
			Usage:      "Optional prefix that can be used to identify your brand, and will appear in the Telnyx generated URLs after the domain name.\n",
			InnerField: "prefix",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "url-shortener-settings.prevent-additional-segments",
			Usage:      "When true, preserves the original message body if URL replacement would increase the number of SMS message parts (segments).",
			InnerField: "prevent_additional_segments",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "url-shortener-settings.replace-blacklist-only",
			Usage:      "Use the link replacement tool only for links that are specifically blacklisted by Telnyx.\n",
			InnerField: "replace_blacklist_only",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "url-shortener-settings.send-webhooks",
			Usage:      "Receive webhooks for when your replaced links are clicked. Webhooks are sent to the webhooks on the messaging profile.\n",
			InnerField: "send_webhooks",
		},
	},
})

var messagingProfilesList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "Lists messaging profiles owned by the authenticated account. Apply the\ndocumented filters and pagination parameters to narrow the result set.",
	Description: "Lists messaging profiles owned by the authenticated account. Apply the\ndocumented filters and pagination parameters to narrow the result set.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Originally: filter[name]",
			QueryPath: "filter",
		},
		&requestflag.Flag[string]{
			Name:      "filter-name-contains",
			Usage:     "Filter profiles by name containing the given string.",
			QueryPath: "filter[name][contains]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-name-eq",
			Usage:     "Filter profiles by exact name match.",
			QueryPath: "filter[name][eq]",
		},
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
	Action:          handleMessagingProfilesList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[string]{
			Name:       "filter.name",
			Usage:      "Filter by name",
			InnerField: "name",
		},
	},
})

var messagingProfilesDelete = cli.Command{
	Name:        "delete",
	Usage:       "Deletes the specified messaging profile and returns the profile's final\nconfiguration.",
	Description: "Deletes the specified messaging profile and returns the profile's final\nconfiguration.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "messaging-profile-id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleMessagingProfilesDelete,
	HideHelpCommand: true,
}

var messagingProfilesListAlphanumericSenderIDs = cli.Command{
	Name:        "list-alphanumeric-sender-ids",
	Usage:       "List all alphanumeric sender IDs associated with a specific messaging profile.",
	Description: "List all alphanumeric sender IDs associated with a specific messaging profile.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "Page number to retrieve (1-based).",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "Number of items to return per page.",
			Default:   20,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleMessagingProfilesListAlphanumericSenderIDs,
	HideHelpCommand: true,
}

var messagingProfilesListPhoneNumbers = cli.Command{
	Name:        "list-phone-numbers",
	Usage:       "Returns the phone numbers currently associated with the specified messaging\nprofile.",
	Description: "Returns the phone numbers currently associated with the specified messaging\nprofile.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "messaging-profile-id",
			Required:  true,
			PathParam: "id",
		},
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
	Action:          handleMessagingProfilesListPhoneNumbers,
	HideHelpCommand: true,
}

var messagingProfilesListShortCodes = cli.Command{
	Name:        "list-short-codes",
	Usage:       "Returns the short codes currently associated with the specified messaging\nprofile.",
	Description: "Returns the short codes currently associated with the specified messaging\nprofile.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "messaging-profile-id",
			Required:  true,
			PathParam: "id",
		},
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
	Action:          handleMessagingProfilesListShortCodes,
	HideHelpCommand: true,
}

var messagingProfilesRetrieveMetrics = cli.Command{
	Name:        "retrieve-metrics",
	Usage:       "Get detailed metrics for a specific messaging profile, broken down by time\ninterval.",
	Description: "Get detailed metrics for a specific messaging profile, broken down by time\ninterval.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "time-frame",
			Usage:     "The time frame for metrics aggregation.",
			Default:   "24h",
			QueryPath: "time_frame",
		},
	},
	Action:          handleMessagingProfilesRetrieveMetrics,
	HideHelpCommand: true,
}

func handleMessagingProfilesCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MessagingProfileNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingProfiles.New(ctx, params, options...)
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
		Title:          "messaging-profiles create",
		Transform:      transform,
	})
}

func handleMessagingProfilesRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("messaging-profile-id") && len(unusedArgs) > 0 {
		cmd.Set("messaging-profile-id", unusedArgs[0])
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
	_, err = client.MessagingProfiles.Get(ctx, cmd.Value("messaging-profile-id").(string), options...)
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
		Title:          "messaging-profiles retrieve",
		Transform:      transform,
	})
}

func handleMessagingProfilesUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("messaging-profile-id") && len(unusedArgs) > 0 {
		cmd.Set("messaging-profile-id", unusedArgs[0])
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

	params := telnyx.MessagingProfileUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingProfiles.Update(
		ctx,
		cmd.Value("messaging-profile-id").(string),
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
		Title:          "messaging-profiles update",
		Transform:      transform,
	})
}

func handleMessagingProfilesList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MessagingProfileListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.MessagingProfiles.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-profiles list",
			Transform:      transform,
		})
	} else {
		iter := client.MessagingProfiles.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-profiles list",
			Transform:      transform,
		})
	}
}

func handleMessagingProfilesDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("messaging-profile-id") && len(unusedArgs) > 0 {
		cmd.Set("messaging-profile-id", unusedArgs[0])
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
	_, err = client.MessagingProfiles.Delete(ctx, cmd.Value("messaging-profile-id").(string), options...)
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
		Title:          "messaging-profiles delete",
		Transform:      transform,
	})
}

func handleMessagingProfilesListAlphanumericSenderIDs(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MessagingProfileListAlphanumericSenderIDsParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.MessagingProfiles.ListAlphanumericSenderIDs(
			ctx,
			cmd.Value("id").(string),
			params,
			options...,
		)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-profiles list-alphanumeric-sender-ids",
			Transform:      transform,
		})
	} else {
		iter := client.MessagingProfiles.ListAlphanumericSenderIDsAutoPaging(
			ctx,
			cmd.Value("id").(string),
			params,
			options...,
		)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-profiles list-alphanumeric-sender-ids",
			Transform:      transform,
		})
	}
}

func handleMessagingProfilesListPhoneNumbers(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("messaging-profile-id") && len(unusedArgs) > 0 {
		cmd.Set("messaging-profile-id", unusedArgs[0])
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

	params := telnyx.MessagingProfileListPhoneNumbersParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.MessagingProfiles.ListPhoneNumbers(
			ctx,
			cmd.Value("messaging-profile-id").(string),
			params,
			options...,
		)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-profiles list-phone-numbers",
			Transform:      transform,
		})
	} else {
		iter := client.MessagingProfiles.ListPhoneNumbersAutoPaging(
			ctx,
			cmd.Value("messaging-profile-id").(string),
			params,
			options...,
		)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-profiles list-phone-numbers",
			Transform:      transform,
		})
	}
}

func handleMessagingProfilesListShortCodes(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("messaging-profile-id") && len(unusedArgs) > 0 {
		cmd.Set("messaging-profile-id", unusedArgs[0])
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

	params := telnyx.MessagingProfileListShortCodesParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.MessagingProfiles.ListShortCodes(
			ctx,
			cmd.Value("messaging-profile-id").(string),
			params,
			options...,
		)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-profiles list-short-codes",
			Transform:      transform,
		})
	} else {
		iter := client.MessagingProfiles.ListShortCodesAutoPaging(
			ctx,
			cmd.Value("messaging-profile-id").(string),
			params,
			options...,
		)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-profiles list-short-codes",
			Transform:      transform,
		})
	}
}

func handleMessagingProfilesRetrieveMetrics(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MessagingProfileGetMetricsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingProfiles.GetMetrics(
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
		Title:          "messaging-profiles retrieve-metrics",
		Transform:      transform,
	})
}
