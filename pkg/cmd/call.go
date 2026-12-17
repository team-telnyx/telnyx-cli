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

var callsDial = requestflag.WithInnerFlags(cli.Command{
	Name:        "dial",
	Usage:       "Dial a number or SIP URI from a given connection. A successful response will\ninclude a `call_leg_id` which can be used to correlate the command with\nsubsequent webhooks.",
	Description: "Dial a number or SIP URI from a given connection. A successful response will\ninclude a `call_leg_id` which can be used to correlate the command with\nsubsequent webhooks.\n\nEmergency calls are not supported.\n\nTo place the call with an AI assistant from the start, include `assistant.id`\nand any per-call overrides in the `assistant` object; Telnyx attempts to warm up\nthe assistant before placing the call and starts it automatically when the\ncalled party answers.\n\n**Expected Webhooks:**\n\n- `call.initiated`\n- `call.answered` or `call.hangup`\n- `call.conversation.created` when the requested assistant conversation is\n  created, or `call.conversation.start_failed` when it could not be started\n  after the called party answered\n- `call.hold` and `call.unhold` if the call is held/unheld\n- `call.machine.detection.ended` if `answering_machine_detection` was requested\n- `call.machine.greeting.ended` if `answering_machine_detection` was requested\n  to detect the end of machine greeting\n- `call.machine.premium.detection.ended` if\n  `answering_machine_detection=premium` was requested\n- `call.machine.premium.greeting.ended` if `answering_machine_detection=premium`\n  was requested and a beep was detected\n- `call.machine.premium.call_screening.detected` if\n  `answering_machine_detection=premium_ios_call_screening_detection` was\n  requested and an Apple Call Screening tone was detected\n- `call.deepfake_detection.result` if `deepfake_detection` was enabled\n- `call.deepfake_detection.error` if `deepfake_detection` was enabled and an\n  error occurred\n- `streaming.started`, `streaming.stopped` or `streaming.failed` if `stream_url`\n  was set\n\nWhen the `record` parameter is set to `record-from-answer`, the response will\ninclude a `recording_id` field.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "connection-id",
			Usage:    "The ID of the Call Control App (formerly ID of the connection) to be used when dialing the destination.",
			Required: true,
			BodyPath: "connection_id",
		},
		&requestflag.Flag[string]{
			Name:     "from",
			Usage:    "The `from` number to be used as the caller id presented to the destination (`to` number). The number should be in +E164 format.",
			Required: true,
			BodyPath: "from",
		},
		&requestflag.Flag[any]{
			Name:     "to",
			Usage:    "The DID or SIP URI to dial out to. Multiple DID or SIP URIs can be provided using an array of strings. For SIP URI destinations, append `;secure=true` or `;secure=srtp` to enable SRTP media encryption for that endpoint, or `;secure=dtls` to enable DTLS media encryption for that endpoint. If `media_encryption` is set to `SRTP` or `DTLS`, it takes precedence over any per-endpoint `secure` URI parameter. For a single string destination, you may append a comma followed by DTMF digits (e.g. `+18004247767,200`) to play those digits as DTMF once the called party answers — equivalent to setting `send_digits_on_answer` separately. If both are present, the explicit `send_digits_on_answer` parameter takes precedence. This shorthand is not supported when `to` is an array.",
			Required: true,
			BodyPath: "to",
		},
		&requestflag.Flag[string]{
			Name:     "answering-machine-detection",
			Usage:    "Enables Answering Machine Detection. Telnyx offers Premium and Standard detections. With Premium detection, when a call is answered, Telnyx runs real-time detection and sends a `call.machine.premium.detection.ended` webhook with one of the following results: `human_residence`, `human_business`, `machine`, `silence` or `fax_detected`. If we detect a beep, we also send a `call.machine.premium.greeting.ended` webhook with the result of `beep_detected`. If we detect a beep before `call.machine.premium.detection.ended` we only send `call.machine.premium.greeting.ended`, and if we detect a beep after `call.machine.premium.detection.ended`, we send both webhooks. With Standard detection, when a call is answered, Telnyx runs real-time detection to determine if it was picked up by a human or a machine and sends an `call.machine.detection.ended` webhook with the analysis result. If `greeting_end` or `detect_words` is used and a `machine` is detected, you will receive another `call.machine.greeting.ended` webhook when the answering machine greeting ends with a beep or silence. If `detect_beep` is used, you will only receive `call.machine.greeting.ended` if a beep is detected. If `answering_machine_detection` is set to `premium_ios_call_screening_detection`, Premium AMD runs with iOS Call Screening support: after an initial `machine` result, Telnyx listens for the iOS call-screening prompt to end or for an Apple Call Screening tone, sends `call.machine.premium.greeting.ended` with `result=prompt_ended` or `call.machine.premium.call_screening.detected` with `result=screening` respectively. When the Apple Call Screening tone is detected, Premium AMD is restarted on the screened call and a `call.machine.premium.detection.ended` webhook with the post-screening classification follows.",
			Default:  "disabled",
			BodyPath: "answering_machine_detection",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "answering-machine-detection-config",
			Usage:    "Optional configuration parameters to modify 'answering_machine_detection' performance. Only `total_analysis_time_millis` and `greeting_duration_millis` parameters are applicable when `premium` is selected as answering_machine_detection. `prompt_end_timeout_millis` is additionally applicable when `premium_ios_call_screening_detection` is selected.",
			BodyPath: "answering_machine_detection_config",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "assistant",
			Usage:    "AI Assistant configuration and per-call overrides. All fields except `id` are optional. Omitted assistant fields use the stored configuration. Supplied `voice_settings` and `transcription` objects replace their stored objects rather than merging individual settings; include every setting you want to retain. `dynamic_variables` are merged, with request values taking precedence.",
			BodyPath: "assistant",
		},
		&requestflag.Flag[string]{
			Name:     "audio-url",
			Usage:    "The URL of a file to be played back to the callee when the call is answered. The URL can point to either a WAV or MP3 file. media_name and audio_url cannot be used together in one request.",
			BodyPath: "audio_url",
		},
		&requestflag.Flag[string]{
			Name:     "billing-group-id",
			Usage:    "Use this field to set the Billing Group ID for the call. Must be a valid and existing Billing Group ID.",
			BodyPath: "billing_group_id",
		},
		&requestflag.Flag[bool]{
			Name:     "bridge-intent",
			Usage:    "Indicates the intent to bridge this call with the call specified in link_to. When bridge_intent is true, link_to becomes required and the from number will be overwritten by the from number from the linked call.",
			Default:  false,
			BodyPath: "bridge_intent",
		},
		&requestflag.Flag[bool]{
			Name:     "bridge-on-answer",
			Usage:    "Whether to automatically bridge answered call to the call specified in link_to. When bridge_on_answer is true, link_to becomes required.",
			Default:  false,
			BodyPath: "bridge_on_answer",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore others Dial commands with the same `command_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "conference-config",
			Usage:    "Optional configuration parameters to dial new participant into a conference.",
			BodyPath: "conference_config",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "conversation-relay-config",
			Usage:    "Starts a Conversation Relay session automatically when the answered/dialed call is answered. This embedded shape is supported on `answer` and `dial`. It uses public field names (`url`, `dtmf_detection`, `greeting`, `voice`, `language`, etc.) and maps them to the underlying Conversation Relay action. `client_state`, `tts_language`, and `transcription_language` inside this object are ignored; use the parent command's `client_state` and `command_id` fields instead.",
			BodyPath: "conversation_relay_config",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "custom-header",
			Usage:    "Custom headers to be added to the SIP INVITE.",
			BodyPath: "custom_headers",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "deepfake-detection",
			Usage:    "Enables deepfake detection on the call. When enabled, audio from the remote party is streamed to a detection service that analyzes whether the voice is AI-generated. Results are delivered via the `call.deepfake_detection.result` webhook.",
			BodyPath: "deepfake_detection",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "dialogflow-config",
			BodyPath: "dialogflow_config",
		},
		&requestflag.Flag[string]{
			Name:     "diversion",
			Usage:    "The `to` number of an active inbound call, in +E164 format. Telnyx checks whether there is currently an active inbound call where `to` matches this `diversion` value and `from` matches the `from` number supplied for this request. If such a call exists, the `from` number is treated as verified (since it is already on an active inbound call to you) and can be used as the caller id for this outbound call.",
			BodyPath: "diversion",
		},
		&requestflag.Flag[bool]{
			Name:     "enable-dialogflow",
			Usage:    "Enables Dialogflow for the current call. The default value is false.",
			Default:  false,
			BodyPath: "enable_dialogflow",
		},
		&requestflag.Flag[bool]{
			Name:     "enable-reconnect",
			Usage:    "Whether Telnyx reconnects to `stream_url` when the WebSocket connection drops unexpectedly. A reconnect uses the same `stream_url`, including its query string, and the same authentication token. Telnyx currently makes up to 4 connection attempts per disconnect, over several seconds. If the connection can't be restored, Telnyx sends a `streaming.failed` webhook and the call continues. When `false`, a disconnect ends the stream; if streaming had already started, Telnyx sends `streaming.stopped` instead of `streaming.failed`. See [Reconnects](https://developers.telnyx.com/docs/voice/programmable-voice/media-streaming#reconnects).",
			Default:  true,
			BodyPath: "enable_reconnect",
		},
		&requestflag.Flag[string]{
			Name:     "from-display-name",
			Usage:    "The `from_display_name` string to be used as the caller id name (SIP From Display Name) presented to the destination (`to` number). The string should have a maximum of 128 characters, containing only letters, numbers, spaces, and -_~!.+ special characters. If ommited, the display name will be the same as the number in the `from` field.",
			BodyPath: "from_display_name",
		},
		&requestflag.Flag[string]{
			Name:     "link-to",
			Usage:    "Use another call's control id for sharing the same call session id",
			BodyPath: "link_to",
		},
		&requestflag.Flag[string]{
			Name:     "media-encryption",
			Usage:    "Defines whether media should be encrypted on the call. For SIP URI destinations, media encryption can also be requested per endpoint with the `secure` URI parameter: `;secure=true` or `;secure=srtp` enables SRTP, and `;secure=dtls` enables DTLS. This parameter, when set to `SRTP` or `DTLS`, takes precedence over the per-endpoint `secure` value.",
			Default:  "disabled",
			BodyPath: "media_encryption",
		},
		&requestflag.Flag[string]{
			Name:     "media-name",
			Usage:    "The media_name of a file to be played back to the callee when the call is answered. The media_name must point to a file previously uploaded to api.telnyx.com/v2/media by the same user/organization. The file must either be a WAV or MP3 file.",
			BodyPath: "media_name",
		},
		&requestflag.Flag[string]{
			Name:     "park-after-unbridge",
			Usage:    "If supplied with the value `self`, the current leg will be parked after unbridge. If not set, the default behavior is to hang up the leg. When park_after_unbridge is set, link_to becomes required.",
			BodyPath: "park_after_unbridge",
		},
		&requestflag.Flag[string]{
			Name:     "preferred-codecs",
			Usage:    "The list of comma-separated codecs in a preferred order for the forked media to be received.",
			BodyPath: "preferred_codecs",
		},
		&requestflag.Flag[bool]{
			Name:     "prevent-double-bridge",
			Usage:    "Prevents bridging and hangs up the call if the target is already bridged. Disabled by default.",
			Default:  false,
			BodyPath: "prevent_double_bridge",
		},
		&requestflag.Flag[string]{
			Name:     "privacy",
			Usage:    "Indicates the privacy level to be used for the call. When set to `id`, caller ID information (name and number) will be hidden from the called party. When set to `none` or omitted, caller ID will be shown normally.",
			BodyPath: "privacy",
		},
		&requestflag.Flag[string]{
			Name:     "record",
			Usage:    "Start recording automatically after an event. Disabled by default.",
			BodyPath: "record",
		},
		&requestflag.Flag[string]{
			Name:     "record-channels",
			Usage:    "Defines which channel should be recorded ('single' or 'dual') when `record` is specified.",
			Default:  "dual",
			BodyPath: "record_channels",
		},
		&requestflag.Flag[string]{
			Name:     "record-custom-file-name",
			Usage:    "The custom recording file name to be used instead of the default `call_leg_id`. Telnyx will still add a Unix timestamp suffix.",
			BodyPath: "record_custom_file_name",
		},
		&requestflag.Flag[string]{
			Name:     "record-format",
			Usage:    "Defines the format of the recording ('wav' or 'mp3') when `record` is specified.",
			Default:  "mp3",
			BodyPath: "record_format",
		},
		&requestflag.Flag[int64]{
			Name:     "record-max-length",
			Usage:    "Defines the maximum length for the recording in seconds when `record` is specified. The minimum value is 0. The maximum value is 43200. The default value is 0 (infinite).",
			Default:  0,
			BodyPath: "record_max_length",
		},
		&requestflag.Flag[[]string]{
			Name:     "record-redaction",
			Usage:    "Applies to the recording started with `record`. Silences spoken details of the given kinds in the recording: `pci` (card number, expiry date, security code), `pii` (personal details such as names, phone numbers, addresses and other identifying numbers) and `phi` (health details such as medications, doses and conditions). Redaction works on English speech only. Redacted recordings are charged at the Deepgram speech-to-text rate.",
			BodyPath: "record_redaction",
		},
		&requestflag.Flag[int64]{
			Name:     "record-timeout-secs",
			Usage:    "The number of seconds that Telnyx will wait for the recording to be stopped if silence is detected when `record` is specified. The timer only starts when the speech is detected. Please note that call transcription is used to detect silence and the related charge will be applied. The minimum value is 0. The default value is 0 (infinite).",
			Default:  0,
			BodyPath: "record_timeout_secs",
		},
		&requestflag.Flag[string]{
			Name:     "record-track",
			Usage:    "The audio track to be recorded. Can be either `both`, `inbound` or `outbound`. If only single track is specified (`inbound`, `outbound`), `channels` configuration is ignored and it will be recorded as mono (single channel).",
			Default:  "both",
			BodyPath: "record_track",
		},
		&requestflag.Flag[string]{
			Name:     "record-trim",
			Usage:    "When set to `trim-silence`, silence will be removed from the beginning and end of the recording.",
			BodyPath: "record_trim",
		},
		&requestflag.Flag[bool]{
			Name:     "retry-on-timeout",
			Usage:    "Whether to keep trying the remaining routing paths (e.g. alternate providers/gateways) for the same destination after `timeout_secs` is reached for the current attempt. When set to `false`, reaching `timeout_secs` aborts the entire dial attempt and the `call.hangup` webhook reports a `hangup_cause` of `no_answer` instead of `timeout`.",
			Default:  true,
			BodyPath: "retry_on_timeout",
		},
		&requestflag.Flag[bool]{
			Name:     "route-to-mobile",
			Usage:    "When set to true, routes the call directly to the mobile device associated with the destination Telnyx Mobile number, bypassing Inbound Calls Interception configured in the Telnyx Portal under Mobile Numbers → select the number → Voice → Call Interception. Use this when transferring an intercepted call to the mobile device to prevent the call from being intercepted again. Defaults to false.",
			Default:  false,
			BodyPath: "route_to_mobile",
		},
		&requestflag.Flag[string]{
			Name:     "send-digits-on-answer",
			Usage:    "DTMF digits to send automatically after the called party answers. Useful for reaching an extension behind an IVR (e.g. `\"200\"` to dial extension 200 once the called party picks up). Allowed characters: `0-9`, `A-D`, `w` (0.5s pause), `W` (1s pause), `*`, `#`. Maximum 64 characters. When omitted, no automatic DTMF is sent. May also be supplied inline by appending `,<digits>` to `to` (e.g. `to=+18004247767,200`); if both forms are present, this explicit field takes precedence.",
			BodyPath: "send_digits_on_answer",
		},
		&requestflag.Flag[bool]{
			Name:     "send-silence-when-idle",
			Usage:    "Generate silence RTP packets when no transmission available.",
			Default:  false,
			BodyPath: "send_silence_when_idle",
		},
		&requestflag.Flag[string]{
			Name:     "sip-auth-password",
			Usage:    "SIP Authentication password used for SIP challenges.",
			BodyPath: "sip_auth_password",
		},
		&requestflag.Flag[string]{
			Name:     "sip-auth-username",
			Usage:    "SIP Authentication username used for SIP challenges.",
			BodyPath: "sip_auth_username",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "sip-header",
			Usage:    "SIP headers to be added to the SIP INVITE request. Currently only User-to-User header is supported.",
			BodyPath: "sip_headers",
		},
		&requestflag.Flag[string]{
			Name:     "sip-region",
			Usage:    "Defines the SIP region to be used for the call.",
			Default:  "US",
			BodyPath: "sip_region",
		},
		&requestflag.Flag[string]{
			Name:     "sip-transport-protocol",
			Usage:    "Defines SIP transport protocol to be used on the call.",
			Default:  "UDP",
			BodyPath: "sip_transport_protocol",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "sound-modifications",
			Usage:    "Use this field to modify sound effects, for example adjust the pitch.",
			BodyPath: "sound_modifications",
		},
		&requestflag.Flag[string]{
			Name:     "stream-auth-token",
			Usage:    "An authentication token to be sent as part of the WebSocket connection when using streaming. Maximum length is 4000 characters.",
			BodyPath: "stream_auth_token",
		},
		&requestflag.Flag[string]{
			Name:     "stream-bidirectional-codec",
			Usage:    "Indicates codec for bidirectional streaming RTP payloads. Used only with stream_bidirectional_mode=rtp. Case sensitive.",
			Default:  "PCMU",
			BodyPath: "stream_bidirectional_codec",
		},
		&requestflag.Flag[string]{
			Name:     "stream-bidirectional-mode",
			Usage:    "Configures method of bidirectional streaming (mp3, rtp).",
			Default:  "mp3",
			BodyPath: "stream_bidirectional_mode",
		},
		&requestflag.Flag[int64]{
			Name:     "stream-bidirectional-sampling-rate",
			Usage:    "Audio sampling rate.",
			Default:  8000,
			BodyPath: "stream_bidirectional_sampling_rate",
		},
		&requestflag.Flag[string]{
			Name:     "stream-bidirectional-target-legs",
			Usage:    "Specifies which call legs should receive the bidirectional stream audio.",
			Default:  "self",
			BodyPath: "stream_bidirectional_target_legs",
		},
		&requestflag.Flag[string]{
			Name:     "stream-codec",
			Usage:    "Specifies the codec to be used for the streamed audio. When set to 'default' or when transcoding is not possible, the codec from the call will be used.",
			Default:  "default",
			BodyPath: "stream_codec",
		},
		&requestflag.Flag[bool]{
			Name:     "stream-establish-before-call-originate",
			Usage:    "Establish websocket connection before dialing the destination. This is useful for cases where the websocket connection takes a long time to establish.",
			Default:  false,
			BodyPath: "stream_establish_before_call_originate",
		},
		&requestflag.Flag[string]{
			Name:     "stream-track",
			Usage:    "Specifies which track should be streamed.",
			Default:  "inbound_track",
			BodyPath: "stream_track",
		},
		&requestflag.Flag[string]{
			Name:     "stream-url",
			Usage:    "The destination WebSocket address where the stream is going to be delivered.",
			BodyPath: "stream_url",
		},
		&requestflag.Flag[string]{
			Name:     "supervise-call-control-id",
			Usage:    "The call leg which will be supervised by the new call.",
			BodyPath: "supervise_call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "supervisor-role",
			Usage:    "The role of the supervisor call. 'barge' means that supervisor call hears and is being heard by both ends of the call (caller & callee). 'whisper' means that only supervised_call_control_id hears supervisor but supervisor can hear everything. 'monitor' means that nobody can hear supervisor call, but supervisor can hear everything on the call.",
			Default:  "barge",
			BodyPath: "supervisor_role",
		},
		&requestflag.Flag[int64]{
			Name:     "time-limit-secs",
			Usage:    "Sets the maximum duration of a Call Control Leg in seconds. If the time limit is reached, the call will hangup and a `call.hangup` webhook with a `hangup_cause` of `time_limit` will be sent. For example, by setting a time limit of 120 seconds, a Call Leg will be automatically terminated two minutes after being answered. The default time limit is 14,400 seconds (4 hours). The maximum allowed call length is 43,200 seconds (12 hours).",
			Default:  14400,
			BodyPath: "time_limit_secs",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-secs",
			Usage:    "The number of seconds that Telnyx will wait for the call to be answered by the destination to which it is being called. If the timeout is reached before an answer is received, the call will hangup and a `call.hangup` webhook with a `hangup_cause` of `timeout` will be sent. Minimum value is 5 seconds. Maximum value is 600 seconds.",
			Default:  30,
			BodyPath: "timeout_secs",
		},
		&requestflag.Flag[bool]{
			Name:     "transcription",
			Usage:    "Enable transcription upon call answer. The default value is false.",
			Default:  false,
			BodyPath: "transcription",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "transcription-config",
			BodyPath: "transcription_config",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "webhook-retries-policies",
			Usage:    "A map of event types to retry policies. Each retry policy contains an array of `retries_ms` specifying the delays between retry attempts in milliseconds. Maximum 5 retries, total delay cannot exceed 60 seconds.",
			BodyPath: "webhook_retries_policies",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-url",
			Usage:    "Use this field to override the URL for which Telnyx will send subsequent webhooks to for this call.",
			BodyPath: "webhook_url",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-url-method",
			Usage:    "HTTP request type used for `webhook_url`.",
			Default:  "POST",
			BodyPath: "webhook_url_method",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "webhook-urls",
			Usage:    "A map of event types to arrays of webhook URLs. When an event of the specified type occurs, the webhook URLs associated with that event type will be called instead of the default webhook URL. Events not mapped here will use the default webhook URL.",
			BodyPath: "webhook_urls",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-urls-method",
			Usage:    "HTTP request method to invoke `webhook_urls`.",
			Default:  "POST",
			BodyPath: "webhook_urls_method",
		},
	},
	Action:          handleCallsDial,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"answering-machine-detection-config": {
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.after-greeting-silence-millis",
			Usage:      "Silence duration threshold after a greeting message or voice for it be considered human.",
			InnerField: "after_greeting_silence_millis",
		},
		&requestflag.InnerFlag[string]{
			Name:       "answering-machine-detection-config.beep-detection-profile",
			Usage:      "Selects which detectors must validate a beep. `both` requires the amplitude and frequency detectors to agree. `freq_only` uses the frequency detector alone, for beeps whose volume is too unsteady for the default profile.",
			InnerField: "beep_detection_profile",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.beep-max-frequency-hz",
			Usage:      "Highest frequency, in Hz, that a tone can reach and still be treated as a beep. Only used when beep detection is active.",
			InnerField: "beep_max_frequency_hz",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.beep-min-frequency-hz",
			Usage:      "Lowest frequency, in Hz, that a tone must reach to be treated as a beep. Raising it above 480 excludes North American ringback (440 + 480 Hz), which can otherwise be reported as a beep when the `freq_only` profile is in use. Only used when beep detection is active.",
			InnerField: "beep_min_frequency_hz",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.beep-min-tone-duration-millis",
			Usage:      "Shortest tone, in milliseconds, that can be treated as a beep. Raising it rejects brief tones such as call-progress blips. Only used when beep detection is active.",
			InnerField: "beep_min_tone_duration_millis",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "answering-machine-detection-config.beep-spectral-confirmation",
			Usage:      "When enabled, a candidate beep must pass an additional spectral check before it is reported. Only used when beep detection is active.",
			InnerField: "beep_spectral_confirmation",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "answering-machine-detection-config.beep-spectral-min-purity",
			Usage:      "Minimum spectral purity, from 0 to 1, for a tone to be treated as a beep. Raising it rejects mixed tones such as ringback, which combines two frequencies. Only used when beep detection is active.",
			InnerField: "beep_spectral_min_purity",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "answering-machine-detection-config.beep-spectral-reject-fax-cng",
			Usage:      "When enabled, the fax CNG tone is rejected rather than reported as a beep. Only used when beep detection is active.",
			InnerField: "beep_spectral_reject_fax_cng",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.beep-spectral-window-millis",
			Usage:      "Length of the spectral confirmation window, in milliseconds. Only used when beep detection is active.",
			InnerField: "beep_spectral_window_millis",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.between-words-silence-millis",
			Usage:      "Maximum threshold for silence between words.",
			InnerField: "between_words_silence_millis",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.greeting-duration-millis",
			Usage:      "Maximum threshold of a human greeting. If greeting longer than this value, considered machine.",
			InnerField: "greeting_duration_millis",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.greeting-silence-duration-millis",
			Usage:      "If machine already detected, maximum threshold for silence between words. If exceeded, the greeting is considered ended.",
			InnerField: "greeting_silence_duration_millis",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.greeting-total-analysis-time-millis",
			Usage:      "If machine already detected, maximum timeout threshold to determine the end of the machine greeting.",
			InnerField: "greeting_total_analysis_time_millis",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.initial-silence-millis",
			Usage:      "If initial silence duration is greater than this value, consider it a machine.",
			InnerField: "initial_silence_millis",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.maximum-number-of-words",
			Usage:      "If number of detected words is greater than this value, consder it a machine.",
			InnerField: "maximum_number_of_words",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.maximum-word-length-millis",
			Usage:      "If a single word lasts longer than this threshold, consider it a machine.",
			InnerField: "maximum_word_length_millis",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.prompt-end-timeout-millis",
			Usage:      "Maximum time Telnyx waits, in milliseconds, for the iOS call-screening prompt to end after Premium AMD initially detects a `machine`. Used when `answering_machine_detection` is `premium_ios_call_screening_detection`. Defaults to 30000 milliseconds.",
			InnerField: "prompt_end_timeout_millis",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.silence-threshold",
			Usage:      "Minimum noise threshold for any analysis.",
			InnerField: "silence_threshold",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "answering-machine-detection-config.total-analysis-time-millis",
			Usage:      "Maximum timeout threshold for overall detection.",
			InnerField: "total_analysis_time_millis",
		},
	},
	"assistant": {
		&requestflag.InnerFlag[string]{
			Name:       "assistant.id",
			Usage:      "The identifier of the AI assistant to use.",
			InnerField: "id",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "assistant.dynamic-variables",
			Usage:      "Map of dynamic variables and their default values. Dynamic variables can be referenced in instructions, greeting, and tool definitions using the `{{variable_name}}` syntax. Call-control-agent automatically merges in `telnyx_call_*` variables (telnyx_call_to, telnyx_call_from, telnyx_conversation_channel, telnyx_agent_target, telnyx_end_user_target, telnyx_call_caller_id_name) and custom header variables.",
			InnerField: "dynamic_variables",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "assistant.external-llm",
			Usage:      "External LLM configuration for bringing your own LLM endpoint.",
			InnerField: "external_llm",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "assistant.fallback-config",
			Usage:      "Fallback LLM configuration used when the primary LLM provider is unavailable.",
			InnerField: "fallback_config",
		},
		&requestflag.InnerFlag[string]{
			Name:       "assistant.greeting",
			Usage:      "Initial greeting text spoken when the assistant starts. Can be plain text for any voice or SSML for `AWS.Polly.<voice_id>` voices. There is a 3,000 character limit.",
			InnerField: "greeting",
		},
		&requestflag.InnerFlag[string]{
			Name:       "assistant.instructions",
			Usage:      "System instructions for the voice assistant. Can be templated with [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables). This will overwrite the instructions set in the assistant configuration.",
			InnerField: "instructions",
		},
		&requestflag.InnerFlag[string]{
			Name:       "assistant.llm-api-key-ref",
			Usage:      "Integration secret identifier for the LLM provider API key. Use this field to reference an [integration secret](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret) containing your LLM provider API key. Supports any LLM provider (OpenAI, Anthropic, etc.).",
			InnerField: "llm_api_key_ref",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "assistant.mcp-servers",
			Usage:      "MCP (Model Context Protocol) server configurations for extending the assistant's capabilities with external tools and data sources.",
			InnerField: "mcp_servers",
		},
		&requestflag.InnerFlag[string]{
			Name:       "assistant.model",
			Usage:      "LLM model override for this call. If omitted, the assistant's configured model is used.",
			InnerField: "model",
		},
		&requestflag.InnerFlag[string]{
			Name:       "assistant.name",
			Usage:      "Assistant name override for this call.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "assistant.observability-settings",
			Usage:      "Observability configuration for the assistant session, including Langfuse integration for tracing and monitoring.",
			InnerField: "observability_settings",
		},
		&requestflag.InnerFlag[string]{
			Name:       "assistant.openai-api-key-ref",
			Usage:      "Deprecated — use `llm_api_key_ref` instead. Integration secret identifier for the OpenAI API key. This field is maintained for backward compatibility; `llm_api_key_ref` is the canonical field name and supports all LLM providers.",
			InnerField: "openai_api_key_ref",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "assistant.tools",
			Usage:      "Inline tool definitions available to the assistant (webhook, retrieval, transfer, hangup, etc.). Overrides the assistant's stored tools if provided.",
			InnerField: "tools",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "assistant.transcription",
			Usage:      "The settings associated with speech to text for the voice assistant. This is only relevant if the assistant uses a text-to-text language model. Any assistant using a model with native audio support (e.g. `fixie-ai/ultravox-v0_4`) will ignore this field.",
			InnerField: "transcription",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "assistant.voice-settings",
			InnerField: "voice_settings",
		},
	},
	"conference-config": {
		&requestflag.InnerFlag[string]{
			Name:       "conference-config.id",
			Usage:      "Conference ID to be joined",
			InnerField: "id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conference-config.beep-enabled",
			Usage:      "Whether a beep sound should be played when the participant joins and/or leaves the conference. Can be used to override the conference-level setting.",
			InnerField: "beep_enabled",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conference-config.conference-name",
			Usage:      "Conference name to be joined",
			InnerField: "conference_name",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "conference-config.early-media",
			Usage:      "Controls the moment when dialled call is joined into conference. If set to `true` user will be joined as soon as media is available (ringback). If `false` user will be joined when call is answered. Defaults to `true`",
			InnerField: "early_media",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "conference-config.end-conference-on-exit",
			Usage:      `Whether the conference should end and all remaining participants be hung up after the participant leaves the conference. Defaults to "false".`,
			InnerField: "end_conference_on_exit",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "conference-config.hold",
			Usage:      `Whether the participant should be put on hold immediately after joining the conference. Defaults to "false".`,
			InnerField: "hold",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conference-config.hold-audio-url",
			Usage:      `The URL of a file to be played to the participant when they are put on hold after joining the conference. hold_media_name and hold_audio_url cannot be used together in one request. Takes effect only when "start_conference_on_create" is set to "false". This property takes effect only if "hold" is set to "true".`,
			InnerField: "hold_audio_url",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conference-config.hold-media-name",
			Usage:      `The media_name of a file to be played to the participant when they are put on hold after joining the conference. The media_name must point to a file previously uploaded to api.telnyx.com/v2/media by the same user/organization. The file must either be a WAV or MP3 file. Takes effect only when "start_conference_on_create" is set to "false". This property takes effect only if "hold" is set to "true".`,
			InnerField: "hold_media_name",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "conference-config.mute",
			Usage:      `Whether the participant should be muted immediately after joining the conference. Defaults to "false".`,
			InnerField: "mute",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "conference-config.soft-end-conference-on-exit",
			Usage:      `Whether the conference should end after the participant leaves the conference. NOTE this doesn't hang up the other participants. Defaults to "false".`,
			InnerField: "soft_end_conference_on_exit",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "conference-config.start-conference-on-create",
			Usage:      `Whether the conference should be started on creation. If the conference isn't started all participants that join are automatically put on hold. Defaults to "true".`,
			InnerField: "start_conference_on_create",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "conference-config.start-conference-on-enter",
			Usage:      `Whether the conference should be started after the participant joins the conference. Defaults to "false".`,
			InnerField: "start_conference_on_enter",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conference-config.supervisor-role",
			Usage:      `Sets the joining participant as a supervisor for the conference. A conference can have multiple supervisors. "barge" means the supervisor enters the conference as a normal participant. This is the same as "none". "monitor" means the supervisor is muted but can hear all participants. "whisper" means that only the specified "whisper_call_control_ids" can hear the supervisor. Defaults to "none".`,
			InnerField: "supervisor_role",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "conference-config.whisper-call-control-ids",
			Usage:      "Array of unique call_control_ids the joining supervisor can whisper to. If none provided, the supervisor will join the conference as a monitoring participant only.",
			InnerField: "whisper_call_control_ids",
		},
	},
	"conversation-relay-config": {
		&requestflag.InnerFlag[string]{
			Name:       "conversation-relay-config.url",
			Usage:      "WebSocket URL for your Conversation Relay server. Must start with `ws://` or `wss://`.",
			InnerField: "url",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "conversation-relay-config.custom-parameters",
			Usage:      "Custom key-value parameters forwarded to the relay session as assistant dynamic variables.",
			InnerField: "custom_parameters",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "conversation-relay-config.dtmf-detection",
			Usage:      "Enable DTMF detection for the relay session.",
			InnerField: "dtmf_detection",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "conversation-relay-config.events",
			Usage:      "An opt-in array of outbound WebSocket message streams to subscribe to. Recognized values are `speaker-events` (sends `agentSpeaking` and `clientSpeaking` messages) and `tokens-played` (sends `tokensPlayed` messages carrying the text just played over text-to-speech). When omitted, none of these messages are sent. Unrecognized values are accepted and ignored. (The TeXML `<ConversationRelay events=\"...\">` attribute accepts the equivalent space-separated string, which is normalized to this array.)",
			InnerField: "events",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conversation-relay-config.greeting",
			Usage:      "Text played when the relay session starts.",
			InnerField: "greeting",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conversation-relay-config.interruptible",
			Usage:      "Controls when caller input can interrupt assistant speech. `any` allows speech or DTMF interruptions; `none` disables interruptions; `speech` allows speech only; `dtmf` allows DTMF only.",
			InnerField: "interruptible",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conversation-relay-config.interruptible-greeting",
			Usage:      "Controls when caller input can interrupt assistant speech. `any` allows speech or DTMF interruptions; `none` disables interruptions; `speech` allows speech only; `dtmf` allows DTMF only.",
			InnerField: "interruptible_greeting",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "conversation-relay-config.interruption-settings",
			Usage:      "Settings for handling caller interruptions during Conversation Relay speech.",
			InnerField: "interruption_settings",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conversation-relay-config.language",
			Usage:      "Default language for both text-to-speech and speech recognition.",
			InnerField: "language",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "conversation-relay-config.languages",
			Usage:      "Per-language TTS and transcription settings.",
			InnerField: "languages",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conversation-relay-config.provider",
			Usage:      "Structured voice provider. Must be supplied together with `structured_provider`.",
			InnerField: "provider",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "conversation-relay-config.structured-provider",
			Usage:      "Provider-specific structured voice settings. Must be supplied together with `provider`; Telnyx sends the value as the nested provider configuration for Conversation Relay.",
			InnerField: "structured_provider",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conversation-relay-config.transcription-engine",
			Usage:      "Engine to use for speech recognition. Legacy values `A` - `Google`, `B` - `Telnyx` are supported for backward compatibility. For Conversation Relay, use this field with `transcription_engine_config`; the `transcription` object is not supported. Any other name is the unique name of a community-registered STT engine: its key goes in `transcription_engine_config.api_key_ref` and its model, if any, in `transcription_engine_config.transcription_model` — see [Community STT engines](/docs/voice/stt/community-engines).",
			InnerField: "transcription_engine",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "conversation-relay-config.transcription-engine-config",
			Usage:      "Engine-specific transcription settings for Conversation Relay. This accepts the same provider-specific options used by the Call Transcription Start command, such as `transcription_model`, without requiring the engine discriminator to be repeated inside this object. With Deepgram Flux (`deepgram/flux`), `interim_results`, `eot_threshold` and `eager_eot_threshold` control the interim prompts and the `eagerEndOfTurn` and `turnResumed` frames sent to your WebSocket server.",
			InnerField: "transcription_engine_config",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conversation-relay-config.tts-provider",
			Usage:      "Text-to-speech provider. If omitted, Telnyx derives it from `voice` or `provider`.",
			InnerField: "tts_provider",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conversation-relay-config.voice",
			Usage:      "The voice to be used by the voice assistant. Currently we support ElevenLabs, Telnyx and AWS voices.\n\n **Supported Providers:**\n- **AWS:** Use `AWS.Polly.<VoiceId>` (e.g., `AWS.Polly.Joanna`). For neural voices, which provide more realistic, human-like speech, append `-Neural` to the `VoiceId` (e.g., `AWS.Polly.Joanna-Neural`). Check the [available voices](https://docs.aws.amazon.com/polly/latest/dg/available-voices.html) for compatibility.\n- **Azure:** Use `Azure.<VoiceId>` (e.g., `Azure.en-CA-ClaraNeural`, `Azure.en-CA-LiamNeural`, `Azure.en-US-BrianMultilingualNeural`, `Azure.en-US-Ava:DragonHDLatestNeural`). For a complete list of voices, go to [Azure Voice Gallery](https://speech.microsoft.com/portal/voicegallery).\n- **ElevenLabs:** Use `ElevenLabs.<ModelId>.<VoiceId>` (e.g., `ElevenLabs.BaseModel.John`). The `ModelId` part is optional. To use ElevenLabs, you must provide your ElevenLabs API key as an integration secret under `\"voice_settings\": {\"api_key_ref\": \"<secret_id>\"}`. See [integration secrets documentation](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret) for details. Check [available voices](https://elevenlabs.io/docs/api-reference/get-voices).\n - **Telnyx:** Use `Telnyx.<model_id>.<voice_id>`\n- **Inworld:** Use `Inworld.<ModelId>.<VoiceId>` (e.g., `Inworld.Mini.Loretta`, `Inworld.Max.Oliver`, `Inworld.TTS2.Loretta`). Supported models: `Mini`, `Max`, `TTS2`.\n- **Fish Audio:** Use `FishAudio.<ModelId>.<VoiceId>` (e.g., `FishAudio.s2.1-pro.<reference_id>`). Supported models: `s3-pro`, `s2.1-pro`, `s2-pro`. `VoiceId` is a Fish Voice-Library reference ID.\n- **Soniox:** Use `Soniox.<ModelId>.<VoiceId>` (e.g., `Soniox.tts-rt-v2.Emma`). Supported model: `tts-rt-v2`. Browse the catalog via the [Voices API](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices). Every voice speaks all supported languages; set `language` to the two-letter ISO 639-1 code of the text, for example `it`. SSML is not supported. Use `voice_settings` to configure `speed` (0.7 to 1.3) and `reduce_silence`.\n- **xAI:** Use `xAI.<VoiceId>` (e.g., `xAI.eve`). Available voices: `eve`, `ara`, `rex`, `sal`, `leo`.\n- **Humain:** Use `Humain.<VoiceId>` (e.g., `Humain.sara-ar`). Available voices: `sara-en`, `abdulaziz-en`, `sara-ar`, `abdulaziz-ar`, `nourah-ar`, `abdullah-ar`. Native Arabic (Saudi dialect) and English voices only — no `ModelId` segment.",
			InnerField: "voice",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "conversation-relay-config.voice-settings",
			Usage:      "The settings associated with the voice selected",
			InnerField: "voice_settings",
		},
	},
	"custom-header": {
		&requestflag.InnerFlag[string]{
			Name:       "custom-header.name",
			Usage:      "The name of the header to add.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "custom-header.value",
			Usage:      "The value of the header.",
			InnerField: "value",
		},
	},
	"deepfake-detection": {
		&requestflag.InnerFlag[bool]{
			Name:       "deepfake-detection.enabled",
			Usage:      "Whether deepfake detection is enabled.",
			InnerField: "enabled",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "deepfake-detection.rtp-timeout",
			Usage:      "Maximum time in seconds to wait for RTP audio before timing out. If no audio is received within this window, detection stops with an error.",
			InnerField: "rtp_timeout",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "deepfake-detection.timeout",
			Usage:      "Maximum time in seconds to wait for a detection result before timing out.",
			InnerField: "timeout",
		},
	},
	"dialogflow-config": {
		&requestflag.InnerFlag[bool]{
			Name:       "dialogflow-config.analyze-sentiment",
			Usage:      "Enable sentiment analysis from Dialogflow.",
			InnerField: "analyze_sentiment",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "dialogflow-config.partial-automated-agent-reply",
			Usage:      "Enable partial automated agent reply from Dialogflow.",
			InnerField: "partial_automated_agent_reply",
		},
	},
	"sip-header": {
		&requestflag.InnerFlag[string]{
			Name:       "sip-header.name",
			Usage:      "The name of the header to add.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "sip-header.value",
			Usage:      "The value of the header.",
			InnerField: "value",
		},
	},
	"sound-modifications": {
		&requestflag.InnerFlag[float64]{
			Name:       "sound-modifications.octaves",
			Usage:      "Adjust the pitch in octaves, values should be between -1 and 1, default 0",
			InnerField: "octaves",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "sound-modifications.pitch",
			Usage:      "Set the pitch directly, value should be > 0, default 1 (lower = lower tone)",
			InnerField: "pitch",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "sound-modifications.semitone",
			Usage:      "Adjust the pitch in semitones, values should be between -14 and 14, default 0",
			InnerField: "semitone",
		},
		&requestflag.InnerFlag[string]{
			Name:       "sound-modifications.track",
			Usage:      "The track to which the sound modifications will be applied. Accepted values are `inbound` or `outbound`",
			InnerField: "track",
		},
	},
	"transcription-config": {
		&requestflag.InnerFlag[string]{
			Name:       "transcription-config.client-state",
			Usage:      "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			InnerField: "client_state",
		},
		&requestflag.InnerFlag[string]{
			Name:       "transcription-config.command-id",
			Usage:      "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			InnerField: "command_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "transcription-config.transcription-engine",
			Usage:      "Engine to use for speech recognition. Legacy values `A` - `Google`, `B` - `Telnyx` are supported for backward compatibility. Any other name is the unique name of a community-registered STT engine, called with the key in `transcription_engine_config.api_key_ref` — see [Community STT engines](/docs/voice/stt/community-engines).",
			InnerField: "transcription_engine",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "transcription-config.transcription-engine-config",
			Usage:      "Engine-specific settings. For a built-in engine, the object matching `transcription_engine`. For a community engine, its settings: the required `api_key_ref`, and an optional `transcription_model`, `language` and `interim_results`.",
			InnerField: "transcription_engine_config",
		},
		&requestflag.InnerFlag[string]{
			Name:       "transcription-config.transcription-tracks",
			Usage:      "Indicates which leg of the call will be transcribed. Use `inbound` for the leg that requested the transcription, `outbound` for the other leg, and `both` for both legs of the call. Will default to `inbound`.",
			InnerField: "transcription_tracks",
		},
	},
})

var callsRetrieveStatus = cli.Command{
	Name:        "retrieve-status",
	Usage:       "Returns the status of a call (data is available 10 minutes after call ended).",
	Description: "Returns the status of a call (data is available 10 minutes after call ended).",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
	},
	Action:          handleCallsRetrieveStatus,
	HideHelpCommand: true,
}

func handleCallsDial(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.CallDialParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Dial(ctx, params, options...)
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
		Title:          "calls dial",
		Transform:      transform,
	})
}

func handleCallsRetrieveStatus(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("call-control-id") && len(unusedArgs) > 0 {
		cmd.Set("call-control-id", unusedArgs[0])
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
	_, err = client.Calls.GetStatus(ctx, cmd.Value("call-control-id").(string), options...)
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
		Title:          "calls retrieve-status",
		Transform:      transform,
	})
}
