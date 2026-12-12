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

var messagesRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Note: This API endpoint can only retrieve messages that are no older than 10\ndays since their creation. If you require messages older than this, please\ngenerate an\n[MDR report.](https://developers.telnyx.com/api-reference/mdr-usage-reports/create-mdr-usage-report)",
	Description: "Note: This API endpoint can only retrieve messages that are no older than 10\ndays since their creation. If you require messages older than this, please\ngenerate an\n[MDR report.](https://developers.telnyx.com/api-reference/mdr-usage-reports/create-mdr-usage-report)",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleMessagesRetrieve,
	HideHelpCommand: true,
}

var messagesCancelScheduled = cli.Command{
	Name:        "cancel-scheduled",
	Usage:       "Cancel a scheduled message that has not yet been sent. Only messages with\n`status=scheduled` and `send_at` more than a minute from now can be cancelled.",
	Description: "Cancel a scheduled message that has not yet been sent. Only messages with\n`status=scheduled` and `send_at` more than a minute from now can be cancelled.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleMessagesCancelScheduled,
	HideHelpCommand: true,
}

var messagesRetrieveGroupMessages = cli.Command{
	Name:        "retrieve-group-messages",
	Usage:       "Retrieve all messages in a group MMS conversation by the group message ID.",
	Description: "Retrieve all messages in a group MMS conversation by the group message ID.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "message-id",
			Required:  true,
			PathParam: "message_id",
		},
	},
	Action:          handleMessagesRetrieveGroupMessages,
	HideHelpCommand: true,
}

var messagesSend = cli.Command{
	Name:        "send",
	Usage:       "Send a message with a Phone Number, Alphanumeric Sender ID, Short Code or Number\nPool.",
	Description: "Send a message with a Phone Number, Alphanumeric Sender ID, Short Code or Number\nPool.\n\nThis endpoint allows you to send a message with any messaging resource. Current\nmessaging resources include: long-code, short-code, number-pool, and\nalphanumeric-sender-id.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "to",
			Usage:    "Receiving address (+E.164 formatted phone number or short code).",
			Required: true,
			BodyPath: "to",
		},
		&requestflag.Flag[bool]{
			Name:     "auto-detect",
			Usage:    "When `true`, rejects the request with error `40328` if `text` is longer than 765 characters and can be encoded as GSM-7, or longer than 670 characters otherwise. This is a character limit on `text` as submitted, before `encoding` or smart encoding is applied, not a count of the parts the message is sent in. Not applied to MMS or to messages sent from an alphanumeric sender ID.",
			Default:  false,
			BodyPath: "auto_detect",
		},
		&requestflag.Flag[string]{
			Name:     "encoding",
			Usage:    "Encoding to use for the message. `auto` (default) uses smart encoding to automatically select the most efficient encoding. `gsm7` forces GSM-7 encoding (returns 400 if message contains characters that cannot be encoded). `ucs2` forces UCS-2 encoding and disables smart encoding. When set, this overrides the messaging profile's `smart_encoding` setting.",
			Default:  "auto",
			BodyPath: "encoding",
		},
		&requestflag.Flag[string]{
			Name:     "from",
			Usage:    "Sending address (+E.164 formatted phone number, alphanumeric sender ID, or short code).\n\n**Required if sending with a phone number, short code, or alphanumeric sender ID.**\n",
			BodyPath: "from",
		},
		&requestflag.Flag[[]string]{
			Name:     "media-url",
			Usage:    "A list of media URLs. The sum of the sizes of all `media_url`s must be no more than 5 MiB.\n\n**Required for MMS**",
			BodyPath: "media_urls",
		},
		&requestflag.Flag[string]{
			Name:     "messaging-profile-id",
			Usage:    "Unique identifier for a messaging profile.\n\n**Required if sending via number pool or with an alphanumeric sender ID.**\n",
			BodyPath: "messaging_profile_id",
		},
		&requestflag.Flag[any]{
			Name:     "send-at",
			Usage:    "ISO 8601 formatted date indicating when to send the message - accurate up till a minute.\n\nThe `send_at` timestamp must be in ISO 8601 format ending in `Z` (UTC), at least 5 minutes and no more than 5 days in the future.",
			BodyPath: "send_at",
		},
		&requestflag.Flag[string]{
			Name:     "subject",
			Usage:    "Subject of multimedia message",
			BodyPath: "subject",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "A list of user-defined tags to help organize and report on messages.",
			BodyPath: "tags",
		},
		&requestflag.Flag[string]{
			Name:     "text",
			Usage:    "Message body (i.e., content) as a non-empty string.\n\n**Required for SMS**",
			BodyPath: "text",
		},
		&requestflag.Flag[string]{
			Name:     "type",
			Usage:    "The protocol for sending the message, either SMS or MMS.",
			BodyPath: "type",
		},
		&requestflag.Flag[bool]{
			Name:     "use-profile-webhooks",
			Usage:    "If the profile this number is associated with has webhooks, use them for delivery notifications. If webhooks are also specified on the message itself, they will be attempted first, then those on the profile.",
			Default:  true,
			BodyPath: "use_profile_webhooks",
		},
		&requestflag.Flag[float64]{
			Name:     "validity-period-secs",
			Usage:    "The number of milliseconds for which the message is valid for delivery. Note: despite the field name, the value is in **milliseconds**. Defaults to 3600000 (1 hour).",
			Default:  3600000,
			BodyPath: "validity_period_secs",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-failover-url",
			Usage:    "The failover URL where webhooks related to this message will be sent if sending to the primary URL fails.",
			BodyPath: "webhook_failover_url",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-url",
			Usage:    "The URL where webhooks related to this message will be sent.",
			BodyPath: "webhook_url",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleMessagesSend,
	HideHelpCommand: true,
}

var messagesSendGroupMms = cli.Command{
	Name:        "send-group-mms",
	Usage:       "Queues an MMS addressed to multiple recipients as a group conversation. Delivery\nevents are reported asynchronously through messaging webhooks.",
	Description: "Queues an MMS addressed to multiple recipients as a group conversation. Delivery\nevents are reported asynchronously through messaging webhooks.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "from",
			Usage:    "Phone number, in +E.164 format, used to send the message.",
			Required: true,
			BodyPath: "from",
		},
		&requestflag.Flag[[]string]{
			Name:     "to",
			Usage:    "A list of destinations. No more than 8 destinations are allowed.",
			Required: true,
			BodyPath: "to",
		},
		&requestflag.Flag[[]string]{
			Name:     "media-url",
			Usage:    "A list of media URLs. The sum of the sizes of all `media_url`s must be no more than 5 MiB.",
			BodyPath: "media_urls",
		},
		&requestflag.Flag[string]{
			Name:     "subject",
			Usage:    "Subject of multimedia message",
			BodyPath: "subject",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "A list of user-defined tags to help organize and report on messages.",
			BodyPath: "tags",
		},
		&requestflag.Flag[string]{
			Name:     "text",
			Usage:    "Message body (i.e., content) as a non-empty string.",
			BodyPath: "text",
		},
		&requestflag.Flag[bool]{
			Name:     "use-profile-webhooks",
			Usage:    "If the profile this number is associated with has webhooks, use them for delivery notifications. If webhooks are also specified on the message itself, they will be attempted first, then those on the profile.",
			Default:  true,
			BodyPath: "use_profile_webhooks",
		},
		&requestflag.Flag[float64]{
			Name:     "validity-period-secs",
			Usage:    "The number of milliseconds for which the message is valid for delivery. Note: despite the field name, the value is in **milliseconds**. Defaults to 3600000 (1 hour).",
			Default:  3600000,
			BodyPath: "validity_period_secs",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-failover-url",
			Usage:    "The failover URL where webhooks related to this message will be sent if sending to the primary URL fails.",
			BodyPath: "webhook_failover_url",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-url",
			Usage:    "The URL where webhooks related to this message will be sent.",
			BodyPath: "webhook_url",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleMessagesSendGroupMms,
	HideHelpCommand: true,
}

var messagesSendLongCode = cli.Command{
	Name:        "send-long-code",
	Usage:       "Queues an outbound SMS or MMS using a long-code sender. Delivery progress and\nfinal disposition are reported asynchronously through messaging webhooks.",
	Description: "Queues an outbound SMS or MMS using a long-code sender. Delivery progress and\nfinal disposition are reported asynchronously through messaging webhooks.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "from",
			Usage:    "Phone number, in +E.164 format, used to send the message.",
			Required: true,
			BodyPath: "from",
		},
		&requestflag.Flag[string]{
			Name:     "to",
			Usage:    "Receiving address (+E.164 formatted phone number or short code).",
			Required: true,
			BodyPath: "to",
		},
		&requestflag.Flag[bool]{
			Name:     "auto-detect",
			Usage:    "When `true`, rejects the request with error `40328` if `text` is longer than 765 characters and can be encoded as GSM-7, or longer than 670 characters otherwise. This is a character limit on `text` as submitted, before `encoding` or smart encoding is applied, not a count of the parts the message is sent in. Not applied to MMS.",
			Default:  false,
			BodyPath: "auto_detect",
		},
		&requestflag.Flag[string]{
			Name:     "encoding",
			Usage:    "Encoding to use for the message. `auto` (default) uses smart encoding to automatically select the most efficient encoding. `gsm7` forces GSM-7 encoding (returns 400 if message contains characters that cannot be encoded). `ucs2` forces UCS-2 encoding and disables smart encoding. When set, this overrides the messaging profile's `smart_encoding` setting.",
			Default:  "auto",
			BodyPath: "encoding",
		},
		&requestflag.Flag[[]string]{
			Name:     "media-url",
			Usage:    "A list of media URLs. The sum of the sizes of all `media_url`s must be no more than 5 MiB.\n\n**Required for MMS**",
			BodyPath: "media_urls",
		},
		&requestflag.Flag[string]{
			Name:     "subject",
			Usage:    "Subject of multimedia message",
			BodyPath: "subject",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "A list of user-defined tags to help organize and report on messages.",
			BodyPath: "tags",
		},
		&requestflag.Flag[string]{
			Name:     "text",
			Usage:    "Message body (i.e., content) as a non-empty string.\n\n**Required for SMS**",
			BodyPath: "text",
		},
		&requestflag.Flag[string]{
			Name:     "type",
			Usage:    "The protocol for sending the message, either SMS or MMS.",
			BodyPath: "type",
		},
		&requestflag.Flag[bool]{
			Name:     "use-profile-webhooks",
			Usage:    "If the profile this number is associated with has webhooks, use them for delivery notifications. If webhooks are also specified on the message itself, they will be attempted first, then those on the profile.",
			Default:  true,
			BodyPath: "use_profile_webhooks",
		},
		&requestflag.Flag[float64]{
			Name:     "validity-period-secs",
			Usage:    "The number of milliseconds for which the message is valid for delivery. Note: despite the field name, the value is in **milliseconds**. Defaults to 3600000 (1 hour).",
			Default:  3600000,
			BodyPath: "validity_period_secs",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-failover-url",
			Usage:    "The failover URL where webhooks related to this message will be sent if sending to the primary URL fails.",
			BodyPath: "webhook_failover_url",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-url",
			Usage:    "The URL where webhooks related to this message will be sent.",
			BodyPath: "webhook_url",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleMessagesSendLongCode,
	HideHelpCommand: true,
}

var messagesSendNumberPool = cli.Command{
	Name:        "send-number-pool",
	Usage:       "Queues an outbound message using a number pool. Telnyx selects an eligible\nsender from the pool according to its messaging profile configuration.",
	Description: "Queues an outbound message using a number pool. Telnyx selects an eligible\nsender from the pool according to its messaging profile configuration.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "messaging-profile-id",
			Usage:    "Unique identifier for a messaging profile.",
			Required: true,
			BodyPath: "messaging_profile_id",
		},
		&requestflag.Flag[string]{
			Name:     "to",
			Usage:    "Receiving address (+E.164 formatted phone number or short code).",
			Required: true,
			BodyPath: "to",
		},
		&requestflag.Flag[bool]{
			Name:     "auto-detect",
			Usage:    "When `true`, rejects the request with error `40328` if `text` is longer than 765 characters and can be encoded as GSM-7, or longer than 670 characters otherwise. This is a character limit on `text` as submitted, before `encoding` or smart encoding is applied, not a count of the parts the message is sent in. Not applied to MMS.",
			Default:  false,
			BodyPath: "auto_detect",
		},
		&requestflag.Flag[string]{
			Name:     "encoding",
			Usage:    "Encoding to use for the message. `auto` (default) uses smart encoding to automatically select the most efficient encoding. `gsm7` forces GSM-7 encoding (returns 400 if message contains characters that cannot be encoded). `ucs2` forces UCS-2 encoding and disables smart encoding. When set, this overrides the messaging profile's `smart_encoding` setting.",
			Default:  "auto",
			BodyPath: "encoding",
		},
		&requestflag.Flag[[]string]{
			Name:     "media-url",
			Usage:    "A list of media URLs. The sum of the sizes of all `media_url`s must be no more than 5 MiB.\n\n**Required for MMS**",
			BodyPath: "media_urls",
		},
		&requestflag.Flag[string]{
			Name:     "subject",
			Usage:    "Subject of multimedia message",
			BodyPath: "subject",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "A list of user-defined tags to help organize and report on messages.",
			BodyPath: "tags",
		},
		&requestflag.Flag[string]{
			Name:     "text",
			Usage:    "Message body (i.e., content) as a non-empty string.\n\n**Required for SMS**",
			BodyPath: "text",
		},
		&requestflag.Flag[string]{
			Name:     "type",
			Usage:    "The protocol for sending the message, either SMS or MMS.",
			BodyPath: "type",
		},
		&requestflag.Flag[bool]{
			Name:     "use-profile-webhooks",
			Usage:    "If the profile this number is associated with has webhooks, use them for delivery notifications. If webhooks are also specified on the message itself, they will be attempted first, then those on the profile.",
			Default:  true,
			BodyPath: "use_profile_webhooks",
		},
		&requestflag.Flag[float64]{
			Name:     "validity-period-secs",
			Usage:    "The number of milliseconds for which the message is valid for delivery. Note: despite the field name, the value is in **milliseconds**. Defaults to 3600000 (1 hour).",
			Default:  3600000,
			BodyPath: "validity_period_secs",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-failover-url",
			Usage:    "The failover URL where webhooks related to this message will be sent if sending to the primary URL fails.",
			BodyPath: "webhook_failover_url",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-url",
			Usage:    "The URL where webhooks related to this message will be sent.",
			BodyPath: "webhook_url",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleMessagesSendNumberPool,
	HideHelpCommand: true,
}

var messagesSendShortCode = cli.Command{
	Name:        "send-short-code",
	Usage:       "Queues an outbound SMS or MMS using a short-code sender. Delivery progress and\nfinal disposition are reported asynchronously through messaging webhooks.",
	Description: "Queues an outbound SMS or MMS using a short-code sender. Delivery progress and\nfinal disposition are reported asynchronously through messaging webhooks.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "from",
			Usage:    "Phone number, in +E.164 format, used to send the message.",
			Required: true,
			BodyPath: "from",
		},
		&requestflag.Flag[string]{
			Name:     "to",
			Usage:    "Receiving address (+E.164 formatted phone number or short code).",
			Required: true,
			BodyPath: "to",
		},
		&requestflag.Flag[bool]{
			Name:     "auto-detect",
			Usage:    "When `true`, rejects the request with error `40328` if `text` is longer than 765 characters and can be encoded as GSM-7, or longer than 670 characters otherwise. This is a character limit on `text` as submitted, before `encoding` or smart encoding is applied, not a count of the parts the message is sent in. Not applied to MMS.",
			Default:  false,
			BodyPath: "auto_detect",
		},
		&requestflag.Flag[string]{
			Name:     "encoding",
			Usage:    "Encoding to use for the message. `auto` (default) uses smart encoding to automatically select the most efficient encoding. `gsm7` forces GSM-7 encoding (returns 400 if message contains characters that cannot be encoded). `ucs2` forces UCS-2 encoding and disables smart encoding. When set, this overrides the messaging profile's `smart_encoding` setting.",
			Default:  "auto",
			BodyPath: "encoding",
		},
		&requestflag.Flag[[]string]{
			Name:     "media-url",
			Usage:    "A list of media URLs. The sum of the sizes of all `media_url`s must be no more than 5 MiB.\n\n**Required for MMS**",
			BodyPath: "media_urls",
		},
		&requestflag.Flag[string]{
			Name:     "subject",
			Usage:    "Subject of multimedia message",
			BodyPath: "subject",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "A list of user-defined tags to help organize and report on messages.",
			BodyPath: "tags",
		},
		&requestflag.Flag[string]{
			Name:     "text",
			Usage:    "Message body (i.e., content) as a non-empty string.\n\n**Required for SMS**",
			BodyPath: "text",
		},
		&requestflag.Flag[string]{
			Name:     "type",
			Usage:    "The protocol for sending the message, either SMS or MMS.",
			BodyPath: "type",
		},
		&requestflag.Flag[bool]{
			Name:     "use-profile-webhooks",
			Usage:    "If the profile this number is associated with has webhooks, use them for delivery notifications. If webhooks are also specified on the message itself, they will be attempted first, then those on the profile.",
			Default:  true,
			BodyPath: "use_profile_webhooks",
		},
		&requestflag.Flag[float64]{
			Name:     "validity-period-secs",
			Usage:    "The number of milliseconds for which the message is valid for delivery. Note: despite the field name, the value is in **milliseconds**. Defaults to 3600000 (1 hour).",
			Default:  3600000,
			BodyPath: "validity_period_secs",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-failover-url",
			Usage:    "The failover URL where webhooks related to this message will be sent if sending to the primary URL fails.",
			BodyPath: "webhook_failover_url",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-url",
			Usage:    "The URL where webhooks related to this message will be sent.",
			BodyPath: "webhook_url",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleMessagesSendShortCode,
	HideHelpCommand: true,
}

var messagesSendWithAlphanumericSender = cli.Command{
	Name:        "send-with-alphanumeric-sender",
	Usage:       "Send an SMS message using an alphanumeric sender ID. This is SMS only.",
	Description: "Send an SMS message using an alphanumeric sender ID. This is SMS only.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "from",
			Usage:    "A valid alphanumeric sender ID on the user's account.",
			Required: true,
			BodyPath: "from",
		},
		&requestflag.Flag[string]{
			Name:     "messaging-profile-id",
			Usage:    "The messaging profile ID to use.",
			Required: true,
			BodyPath: "messaging_profile_id",
		},
		&requestflag.Flag[string]{
			Name:     "text",
			Usage:    "The message body.",
			Required: true,
			BodyPath: "text",
		},
		&requestflag.Flag[string]{
			Name:     "to",
			Usage:    "Receiving address (+E.164 formatted phone number).",
			Required: true,
			BodyPath: "to",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "A list of user-defined tags to help organize and report on messages.",
			BodyPath: "tags",
		},
		&requestflag.Flag[bool]{
			Name:     "use-profile-webhooks",
			Usage:    "If true, use the messaging profile's webhook settings.",
			BodyPath: "use_profile_webhooks",
		},
		&requestflag.Flag[float64]{
			Name:     "validity-period-secs",
			Usage:    "The number of milliseconds for which the message is valid for delivery. Note: despite the field name, the value is in **milliseconds**. Defaults to 3600000 (1 hour).",
			Default:  3600000,
			BodyPath: "validity_period_secs",
		},
		&requestflag.Flag[*string]{
			Name:     "webhook-failover-url",
			Usage:    "Failover callback URL for delivery status updates.",
			BodyPath: "webhook_failover_url",
		},
		&requestflag.Flag[*string]{
			Name:     "webhook-url",
			Usage:    "Callback URL for delivery status updates.",
			BodyPath: "webhook_url",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleMessagesSendWithAlphanumericSender,
	HideHelpCommand: true,
}

var messagesWhatsapp = requestflag.WithInnerFlags(cli.Command{
	Name:        "whatsapp",
	Usage:       "Sends a WhatsApp message using a Telnyx WhatsApp-enabled number. The message\nbody, interactive elements, media, location, and reaction content are specified\nin the `whatsapp_message` field. Delivery progress and final disposition are\nreported asynchronously through messaging webhooks.",
	Description: "Sends a WhatsApp message using a Telnyx WhatsApp-enabled number. The message\nbody, interactive elements, media, location, and reaction content are specified\nin the `whatsapp_message` field. Delivery progress and final disposition are\nreported asynchronously through messaging webhooks.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "from",
			Usage:    "Phone number in +E.164 format associated with Whatsapp account",
			Required: true,
			BodyPath: "from",
		},
		&requestflag.Flag[string]{
			Name:     "to",
			Usage:    "Recipient phone number in +E.164 format, or the business-scoped user ID (BSUID) of a WhatsApp user who hides their phone number, for example `US.13491208655302741918`. Authentication templates cannot be sent to a BSUID.",
			Required: true,
			BodyPath: "to",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "whatsapp-message",
			Required: true,
			BodyPath: "whatsapp_message",
		},
		&requestflag.Flag[string]{
			Name:     "messaging-profile-id",
			Usage:    "Messaging profile ID - required if the 'from' number is not SMS-enabled",
			BodyPath: "messaging_profile_id",
		},
		&requestflag.Flag[string]{
			Name:     "type",
			Usage:    `Message type - must be set to "WHATSAPP"`,
			BodyPath: "type",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-failover-url",
			Usage:    "The failover URL where webhooks related to this message will be sent if the primary `webhook_url` is unreachable.",
			BodyPath: "webhook_failover_url",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-url",
			Usage:    "The URL where webhooks related to this message will be sent.",
			BodyPath: "webhook_url",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleMessagesWhatsapp,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"whatsapp-message": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "whatsapp-message.audio",
			InnerField: "audio",
		},
		&requestflag.InnerFlag[string]{
			Name:       "whatsapp-message.biz-opaque-callback-data",
			Usage:      "custom data to return with status update",
			InnerField: "biz_opaque_callback_data",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "whatsapp-message.contacts",
			InnerField: "contacts",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "whatsapp-message.document",
			InnerField: "document",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "whatsapp-message.image",
			InnerField: "image",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "whatsapp-message.interactive",
			InnerField: "interactive",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "whatsapp-message.location",
			InnerField: "location",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "whatsapp-message.reaction",
			InnerField: "reaction",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "whatsapp-message.sticker",
			InnerField: "sticker",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "whatsapp-message.template",
			Usage:      "Template message object. Provide either template_id or name + language to identify the template.",
			InnerField: "template",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "whatsapp-message.text",
			Usage:      "Text message content. Can only be sent within a 24-hour customer service window.",
			InnerField: "text",
		},
		&requestflag.InnerFlag[string]{
			Name:       "whatsapp-message.type",
			Usage:      `Allowed values: "audio", "document", "image", "sticker", "video", "interactive", "location", "template", "reaction", "contacts", "text".`,
			InnerField: "type",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "whatsapp-message.video",
			InnerField: "video",
		},
	},
})

func handleMessagesRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Messages.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "messages retrieve",
		Transform:      transform,
	})
}

func handleMessagesCancelScheduled(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Messages.CancelScheduled(ctx, cmd.Value("id").(string), options...)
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
		Title:          "messages cancel-scheduled",
		Transform:      transform,
	})
}

func handleMessagesRetrieveGroupMessages(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("message-id") && len(unusedArgs) > 0 {
		cmd.Set("message-id", unusedArgs[0])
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
	_, err = client.Messages.GetGroupMessages(ctx, cmd.Value("message-id").(string), options...)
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
		Title:          "messages retrieve-group-messages",
		Transform:      transform,
	})
}

func handleMessagesSend(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MessageSendParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messages.Send(ctx, params, options...)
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
		Title:          "messages send",
		Transform:      transform,
	})
}

func handleMessagesSendGroupMms(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MessageSendGroupMmsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messages.SendGroupMms(ctx, params, options...)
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
		Title:          "messages send-group-mms",
		Transform:      transform,
	})
}

func handleMessagesSendLongCode(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MessageSendLongCodeParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messages.SendLongCode(ctx, params, options...)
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
		Title:          "messages send-long-code",
		Transform:      transform,
	})
}

func handleMessagesSendNumberPool(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MessageSendNumberPoolParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messages.SendNumberPool(ctx, params, options...)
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
		Title:          "messages send-number-pool",
		Transform:      transform,
	})
}

func handleMessagesSendShortCode(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MessageSendShortCodeParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messages.SendShortCode(ctx, params, options...)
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
		Title:          "messages send-short-code",
		Transform:      transform,
	})
}

func handleMessagesSendWithAlphanumericSender(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MessageSendWithAlphanumericSenderParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messages.SendWithAlphanumericSender(ctx, params, options...)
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
		Title:          "messages send-with-alphanumeric-sender",
		Transform:      transform,
	})
}

func handleMessagesWhatsapp(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MessageWhatsappParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messages.Whatsapp(ctx, params, options...)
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
		Title:          "messages whatsapp",
		Transform:      transform,
	})
}
