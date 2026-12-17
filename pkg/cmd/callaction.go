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

var callsActionsAddAIAssistantMessages = cli.Command{
	Name:        "add-ai-assistant-messages",
	Usage:       "Add messages to the conversation started by an AI assistant on the call.",
	Description: "Add messages to the conversation started by an AI assistant on the call.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "message",
			Usage:    "The messages to add to the conversation.",
			BodyPath: "messages",
		},
		&requestflag.Flag[bool]{
			Name:     "trigger-response",
			Usage:    "When `true`, the injected messages immediately trigger an assistant response/turn instead of waiting for the next natural turn or idle timeout. This may interrupt a user who is still speaking. How the turn starts depends on the last message in `messages`: if it is a `user` message, the assistant responds to that message as if the caller had said it, whether or not `trigger_response` is set. Any other last role (`system`, `developer`, `assistant`, `tool`) starts a turn with no new user input, as after a long silence. When `trigger_response` is not set, a payload that does not end in a `user` message is context only and does not start a turn. GPT Live models (`openai/gpt-live-*`) do not support a forced mid-session turn: injected `system`, `developer`, and `assistant` content is appended to the Live session's instructions and the model brings it into its next turn on its own; an injected `tool` record is not forwarded to the Live session, so it stays context only and never reaches the Live model. Any of `user`, `system`, `developer`, or `assistant` is the supported way to get content into the Live session.",
			Default:  false,
			BodyPath: "trigger_response",
		},
	},
	Action:          handleCallsActionsAddAIAssistantMessages,
	HideHelpCommand: true,
}

var callsActionsAnswer = requestflag.WithInnerFlags(cli.Command{
	Name:        "answer",
	Usage:       "Answer an incoming call. You must issue this command before executing subsequent\ncommands on an incoming call.",
	Description: "Answer an incoming call. You must issue this command before executing subsequent\ncommands on an incoming call.\n\nTo answer with an AI assistant, include `assistant.id` and any per-call\noverrides in the `assistant` object. Telnyx attempts to warm up the assistant\nbefore answering the call, then starts the assistant automatically when the call\nis answered. Do not also send `ai_assistant_start` for this flow. The HTTP\nsuccess response can arrive before the call is answered; use the `call.answered`\nwebhook to track the answer. If warm-up fails, Telnyx falls back to starting the\nassistant after answering.\n\nWhen `assistant.id` is supplied, obtain the conversation ID from\n`data.payload.conversation_id` in the\n[call.conversation.created](/api-reference/callbacks/call-conversation-created)\nwebhook and correlate it using `data.payload.call_control_id`. The `answer` HTTP\nresponse does not include `conversation_id`. The created event is emitted during\nassistant startup and does not indicate that the assistant is ready to speak.\n\nSet the assistant voice with `assistant.voice_settings.voice` and speech-to-text\nsettings with `assistant.transcription`. You can reuse one stored assistant with\ndifferent per-call settings. Warm-up prepares assistant configuration and\ndependencies; it does not wait for the greeting audio to be ready or guarantee\nzero silence after answer. A plain `answer` followed by `ai_assistant_start`\nperforms assistant startup after the call has already been answered.\n\n**Expected Webhooks:**\n\n- `call.answered`\n- `call.conversation.created` when the requested assistant conversation is\n  created\n- `call.hold` and `call.unhold` if the call is held/unheld\n- `call.deepfake_detection.result` if `deepfake_detection` was enabled\n- `call.deepfake_detection.error` if `deepfake_detection` was enabled and an\n  error occurred\n- `streaming.started`, `streaming.stopped` or `streaming.failed` if `stream_url`\n  was set\n\nWhen the `record` parameter is set to `record-from-answer`, the response will\ninclude a `recording_id` field.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "assistant",
			Usage:    "AI Assistant configuration and per-call overrides. All fields except `id` are optional. Omitted assistant fields use the stored configuration. Supplied `voice_settings` and `transcription` objects replace their stored objects rather than merging individual settings; include every setting you want to retain. `dynamic_variables` are merged, with request values taking precedence.",
			BodyPath: "assistant",
		},
		&requestflag.Flag[string]{
			Name:     "billing-group-id",
			Usage:    "Use this field to set the Billing Group ID for the call. Must be a valid and existing Billing Group ID.",
			BodyPath: "billing_group_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "conversation-relay-config",
			Usage:    "Starts a Conversation Relay session automatically when the answered/dialed call is answered. This embedded shape is supported on `answer` and `dial`. It uses public field names (`url`, `dtmf_detection`, `greeting`, `voice`, `language`, etc.) and maps them to the underlying Conversation Relay action. `client_state`, `tts_language`, and `transcription_language` inside this object are ignored; use the parent command's `client_state` and `command_id` fields instead.",
			BodyPath: "conversation_relay_config",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "custom-header",
			Usage:    "Custom headers to be added to the SIP INVITE response.",
			BodyPath: "custom_headers",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "deepfake-detection",
			Usage:    "Enables deepfake detection on the call. When enabled, audio from the remote party is streamed to a detection service that analyzes whether the voice is AI-generated. Results are delivered via the `call.deepfake_detection.result` webhook.",
			BodyPath: "deepfake_detection",
		},
		&requestflag.Flag[bool]{
			Name:     "enable-reconnect",
			Usage:    "Whether Telnyx reconnects to `stream_url` when the WebSocket connection drops unexpectedly. A reconnect uses the same `stream_url`, including its query string, and the same authentication token. Telnyx currently makes up to 4 connection attempts per disconnect, over several seconds. If the connection can't be restored, Telnyx sends a `streaming.failed` webhook and the call continues. When `false`, a disconnect ends the stream; if streaming had already started, Telnyx sends `streaming.stopped` instead of `streaming.failed`. See [Reconnects](https://developers.telnyx.com/docs/voice/programmable-voice/media-streaming#reconnects).",
			Default:  true,
			BodyPath: "enable_reconnect",
		},
		&requestflag.Flag[string]{
			Name:     "preferred-codecs",
			Usage:    "The list of comma-separated codecs in a preferred order for the forked media to be received.",
			BodyPath: "preferred_codecs",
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
			Name:     "send-silence-when-idle",
			Usage:    "Generate silence RTP packets when no transmission available.",
			Default:  false,
			BodyPath: "send_silence_when_idle",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "sip-header",
			Usage:    "SIP headers to be added to the SIP INVITE response. Currently only User-to-User header is supported.",
			BodyPath: "sip_headers",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "sound-modifications",
			Usage:    "Use this field to modify sound effects, for example adjust the pitch.",
			BodyPath: "sound_modifications",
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
		&requestflag.Flag[bool]{
			Name:     "transcription",
			Usage:    "Enable standalone call transcription upon call answer. The default value is false. Configure this feature with `transcription_config`. To configure speech recognition for an AI assistant, use `assistant.transcription` instead.",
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
			Usage:    "A map of event types to arrays of webhook URLs. When an event of the specified type occurs, the webhook URLs associated with that event type will be called instead of `webhook_url`. Events not mapped here will use the default `webhook_url`.",
			BodyPath: "webhook_urls",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-urls-method",
			Usage:    "HTTP request method to invoke `webhook_urls`.",
			Default:  "POST",
			BodyPath: "webhook_urls_method",
		},
	},
	Action:          handleCallsActionsAnswer,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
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

var callsActionsBridge = cli.Command{
	Name:        "bridge",
	Usage:       "Bridge two call control calls.",
	Description: "Bridge two call control calls.\n\n**Expected Webhooks:**\n\n- `call.bridged` for Leg A\n- `call.bridged` for Leg B",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id-to-bridge",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "call-control-id-to-bridge-with",
			Usage:    "The Call Control ID of the call you want to bridge with, can't be used together with queue parameter or video_room_id parameter.",
			BodyPath: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[bool]{
			Name:     "hold-after-unbridge",
			Usage:    "Specifies behavior after the bridge ends. If set to `true`, the current leg will be put on hold after unbridge instead of being hung up.",
			BodyPath: "hold_after_unbridge",
		},
		&requestflag.Flag[string]{
			Name:     "mute-dtmf",
			Usage:    "When enabled, DTMF tones are not passed to the call participant. The webhooks containing the DTMF information will be sent.",
			Default:  "none",
			BodyPath: "mute_dtmf",
		},
		&requestflag.Flag[string]{
			Name:     "park-after-unbridge",
			Usage:    "Specifies behavior after the bridge ends (i.e. the opposite leg either hangs up or is transferred). If supplied with the value `self`, the current leg will be parked after unbridge. If not set, the default behavior is to hang up the leg.",
			BodyPath: "park_after_unbridge",
		},
		&requestflag.Flag[bool]{
			Name:     "play-ringtone",
			Usage:    "Specifies whether to play a ringtone if the call you want to bridge with has not yet been answered.",
			Default:  false,
			BodyPath: "play_ringtone",
		},
		&requestflag.Flag[bool]{
			Name:     "prevent-double-bridge",
			Usage:    "When set to `true`, it prevents bridging if the target call is already bridged to another call. Disabled by default.",
			Default:  false,
			BodyPath: "prevent_double_bridge",
		},
		&requestflag.Flag[string]{
			Name:     "queue",
			Usage:    "The name of the queue you want to bridge with, can't be used together with call_control_id parameter or video_room_id parameter. Bridging with a queue means bridging with the first call in the queue. The call will always be removed from the queue regardless of whether bridging succeeds. Returns an error when the queue is empty.",
			BodyPath: "queue",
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
		&requestflag.Flag[string]{
			Name:     "ringtone",
			Usage:    "Specifies which country ringtone to play when `play_ringtone` is set to `true`. If not set, the US ringtone will be played.",
			Default:  "us",
			BodyPath: "ringtone",
		},
		&requestflag.Flag[string]{
			Name:     "video-room-context",
			Usage:    "The additional parameter that will be passed to the video conference. It is a text field and the user can decide how to use it. For example, you can set the participant name or pass JSON text. It can be used only with video_room_id parameter.",
			BodyPath: "video_room_context",
		},
		&requestflag.Flag[string]{
			Name:     "video-room-id",
			Usage:    "The ID of the video room you want to bridge with, can't be used together with call_control_id parameter or queue parameter.",
			BodyPath: "video_room_id",
		},
	},
	Action:          handleCallsActionsBridge,
	HideHelpCommand: true,
}

var callsActionsEnqueue = cli.Command{
	Name:        "enqueue",
	Usage:       "Places the call into a queue, where it waits until it is removed or bridged to\nanother leg. Queue behavior is configured through the request body.",
	Description: "Places the call into a queue, where it waits until it is removed or bridged to\nanother leg. Queue behavior is configured through the request body.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "queue-name",
			Usage:    "The name of the queue the call should be put in. If a queue with a given name doesn't exist yet it will be created.",
			Required: true,
			BodyPath: "queue_name",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[bool]{
			Name:     "keep-after-hangup",
			Usage:    "If set to true, the call will remain in the queue after hangup. In this case bridging to such call will fail with necessary information needed to re-establish the call.",
			Default:  false,
			BodyPath: "keep_after_hangup",
		},
		&requestflag.Flag[int64]{
			Name:     "max-size",
			Usage:    "The maximum number of calls allowed in the queue at a given time. Can't be modified for an existing queue.",
			Default:  100,
			BodyPath: "max_size",
		},
		&requestflag.Flag[int64]{
			Name:     "max-wait-time-secs",
			Usage:    "The number of seconds after which the call will be removed from the queue.",
			BodyPath: "max_wait_time_secs",
		},
	},
	Action:          handleCallsActionsEnqueue,
	HideHelpCommand: true,
}

var callsActionsGather = cli.Command{
	Name:        "gather",
	Usage:       "Gather DTMF signals to build interactive menus.",
	Description: "Gather DTMF signals to build interactive menus.\n\nYou can pass a list of valid digits. The `Answer` command must be issued before\nthe `gather` command.\n\n**Expected Webhooks:**\n\n- `call.dtmf.received` (you may receive many of these webhooks)\n- `call.gather.ended`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "gather-id",
			Usage:    "An id that will be sent back in the corresponding `call.gather.ended` webhook. Will be randomly generated if not specified.",
			BodyPath: "gather_id",
		},
		&requestflag.Flag[int64]{
			Name:     "initial-timeout-millis",
			Usage:    "The number of milliseconds to wait for the first DTMF.",
			Default:  5000,
			BodyPath: "initial_timeout_millis",
		},
		&requestflag.Flag[int64]{
			Name:     "inter-digit-timeout-millis",
			Usage:    "The number of milliseconds to wait for input between digits.",
			Default:  5000,
			BodyPath: "inter_digit_timeout_millis",
		},
		&requestflag.Flag[int64]{
			Name:     "maximum-digits",
			Usage:    "The maximum number of digits to fetch. This parameter has a maximum value of 128.",
			Default:  128,
			BodyPath: "maximum_digits",
		},
		&requestflag.Flag[int64]{
			Name:     "minimum-digits",
			Usage:    "The minimum number of digits to fetch. This parameter has a minimum value of 1.",
			Default:  1,
			BodyPath: "minimum_digits",
		},
		&requestflag.Flag[string]{
			Name:     "terminating-digit",
			Usage:    "The digit used to terminate input if fewer than `maximum_digits` digits have been gathered. Set to an empty string to disable the terminating digit entirely, so that a digit such as `#` can be collected as input per `valid_digits`.",
			Default:  "#",
			BodyPath: "terminating_digit",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-millis",
			Usage:    "The number of milliseconds to wait to complete the request.",
			Default:  60000,
			BodyPath: "timeout_millis",
		},
		&requestflag.Flag[string]{
			Name:     "valid-digits",
			Usage:    "A list of all digits accepted as valid.",
			Default:  "0123456789#*",
			BodyPath: "valid_digits",
		},
	},
	Action:          handleCallsActionsGather,
	HideHelpCommand: true,
}

var callsActionsGatherUsingAI = requestflag.WithInnerFlags(cli.Command{
	Name:        "gather-using-ai",
	Usage:       "Gather parameters defined in the request payload using a voice assistant.",
	Description: "Gather parameters defined in the request payload using a voice assistant.\n\nYou can pass parameters described as a JSON Schema object and the voice\nassistant will attempt to gather these informations.\n\n**Expected Webhooks:**\n\n- [`call.conversation.created`](/api-reference/callbacks/call-conversation-created)\n  includes `conversation_id` during startup\n- `call.ai_gather.ended`\n- `call.conversation.ended`\n- `call.ai_gather.partial_results` (if `send_partial_results` is set to `true`)\n- `call.ai_gather.message_history_updated` (if `send_message_history_updates` is\n  set to `true`)",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "parameters",
			Usage:    "The parameters described as a JSON Schema object that needs to be gathered by the voice assistant. See the [JSON Schema reference](https://json-schema.org/understanding-json-schema) for documentation about the format",
			Required: true,
			BodyPath: "parameters",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "assistant",
			Usage:    "Assistant configuration including choice of LLM, custom instructions, and tools.",
			BodyPath: "assistant",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "gather-ended-speech",
			Usage:    "Text that will be played when the gathering has finished. There is a 3,000 character limit.",
			BodyPath: "gather_ended_speech",
		},
		&requestflag.Flag[string]{
			Name:     "greeting",
			Usage:    "Text that will be played when the gathering starts, if none then nothing will be played when the gathering starts. The greeting can be text for any voice or SSML for `AWS.Polly.<voice_id>` voices. There is a 3,000 character limit.",
			BodyPath: "greeting",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "interruption-settings",
			Usage:    "Settings for handling user interruptions during assistant speech",
			BodyPath: "interruption_settings",
		},
		&requestflag.Flag[string]{
			Name:     "language",
			Usage:    "Language to use for speech recognition",
			Default:  "en",
			BodyPath: "language",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "message-history",
			Usage:    "The message history you want the voice assistant to be aware of, this can be useful to keep the context of the conversation, or to pass additional information to the voice assistant.",
			BodyPath: "message_history",
		},
		&requestflag.Flag[string]{
			Name:     "pronunciation-dict-id",
			Usage:    "The ID of a pronunciation dictionary to use for this gather.",
			BodyPath: "pronunciation_dict_id",
		},
		&requestflag.Flag[bool]{
			Name:     "send-message-history-updates",
			Usage:    "Default is `false`. If set to `true`, the voice assistant will send updates to the message history via the `call.ai_gather.message_history_updated` callback in real time as the message history is updated.",
			BodyPath: "send_message_history_updates",
		},
		&requestflag.Flag[bool]{
			Name:     "send-partial-results",
			Usage:    "Default is `false`. If set to `true`, the voice assistant will send partial results via the `call.ai_gather.partial_results` callback in real time as individual fields are gathered. If set to `false`, the voice assistant will only send the final result via the `call.ai_gather.ended` callback.",
			BodyPath: "send_partial_results",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-millis",
			Usage:    "Override the time to wait for the user response (in milliseconds).",
			BodyPath: "timeout_millis",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "transcription",
			Usage:    "The settings associated with speech to text for the voice assistant. This is only relevant if the assistant uses a text-to-text language model. Any assistant using a model with native audio support (e.g. `fixie-ai/ultravox-v0_4`) will ignore this field.",
			BodyPath: "transcription",
		},
		&requestflag.Flag[int64]{
			Name:     "user-response-timeout-ms",
			Usage:    "The maximum time in milliseconds to wait for user response before timing out.",
			Default:  10000,
			BodyPath: "user_response_timeout_ms",
		},
		&requestflag.Flag[string]{
			Name:     "voice",
			Usage:    "The voice to be used by the voice assistant. Currently we support ElevenLabs, Telnyx and AWS voices.\n\n **Supported Providers:**\n- **AWS:** Use `AWS.Polly.<VoiceId>` (e.g., `AWS.Polly.Joanna`). For neural voices, which provide more realistic, human-like speech, append `-Neural` to the `VoiceId` (e.g., `AWS.Polly.Joanna-Neural`). Check the [available voices](https://docs.aws.amazon.com/polly/latest/dg/available-voices.html) for compatibility.\n- **Azure:** Use `Azure.<VoiceId>` (e.g., `Azure.en-CA-ClaraNeural`, `Azure.en-CA-LiamNeural`, `Azure.en-US-BrianMultilingualNeural`, `Azure.en-US-Ava:DragonHDLatestNeural`). For a complete list of voices, go to [Azure Voice Gallery](https://speech.microsoft.com/portal/voicegallery).\n- **ElevenLabs:** Use `ElevenLabs.<ModelId>.<VoiceId>` (e.g., `ElevenLabs.BaseModel.John`). The `ModelId` part is optional. To use ElevenLabs, you must provide your ElevenLabs API key as an integration secret under `\"voice_settings\": {\"api_key_ref\": \"<secret_id>\"}`. See [integration secrets documentation](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret) for details. Check [available voices](https://elevenlabs.io/docs/api-reference/get-voices).\n - **Telnyx:** Use `Telnyx.<model_id>.<voice_id>`\n- **Inworld:** Use `Inworld.<ModelId>.<VoiceId>` (e.g., `Inworld.Mini.Loretta`, `Inworld.Max.Oliver`, `Inworld.TTS2.Loretta`). Supported models: `Mini`, `Max`, `TTS2`.\n- **Fish Audio:** Use `FishAudio.<ModelId>.<VoiceId>` (e.g., `FishAudio.s2.1-pro.<reference_id>`). Supported models: `s3-pro`, `s2.1-pro`, `s2-pro`. `VoiceId` is a Fish Voice-Library reference ID.\n- **Soniox:** Use `Soniox.<ModelId>.<VoiceId>` (e.g., `Soniox.tts-rt-v2.Emma`). Supported model: `tts-rt-v2`. Browse the catalog via the [Voices API](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices). Every voice speaks all supported languages; set `language` to the two-letter ISO 639-1 code of the text, for example `it`. SSML is not supported. Use `voice_settings` to configure `speed` (0.7 to 1.3) and `reduce_silence`.\n- **xAI:** Use `xAI.<VoiceId>` (e.g., `xAI.eve`). Available voices: `eve`, `ara`, `rex`, `sal`, `leo`.\n- **Humain:** Use `Humain.<VoiceId>` (e.g., `Humain.sara-ar`). Available voices: `sara-en`, `abdulaziz-en`, `sara-ar`, `abdulaziz-ar`, `nourah-ar`, `abdullah-ar`. Native Arabic (Saudi dialect) and English voices only — no `ModelId` segment.",
			Default:  "Telnyx.KokoroTTS.af",
			BodyPath: "voice",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "voice-settings",
			Usage:    "The settings associated with the voice selected",
			BodyPath: "voice_settings",
		},
	},
	Action:          handleCallsActionsGatherUsingAI,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"assistant": {
		&requestflag.InnerFlag[string]{
			Name:       "assistant.instructions",
			Usage:      "The system instructions that the voice assistant uses during the gather command",
			InnerField: "instructions",
		},
		&requestflag.InnerFlag[string]{
			Name:       "assistant.model",
			Usage:      "The model to be used by the voice assistant.",
			InnerField: "model",
		},
		&requestflag.InnerFlag[string]{
			Name:       "assistant.openai-api-key-ref",
			Usage:      "This is necessary only if the model selected is from OpenAI. You would pass the `identifier` for an integration secret [/v2/integration_secrets](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret) that refers to your OpenAI API Key. Warning: Free plans are unlikely to work with this integration.",
			InnerField: "openai_api_key_ref",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "assistant.tools",
			Usage:      "The tools that the voice assistant can use.",
			InnerField: "tools",
		},
	},
	"interruption-settings": {
		&requestflag.InnerFlag[bool]{
			Name:       "interruption-settings.enable",
			Usage:      "When true, allows users to interrupt the assistant while speaking",
			InnerField: "enable",
		},
	},
	"message-history": {
		&requestflag.InnerFlag[string]{
			Name:       "message-history.content",
			Usage:      "The content of the message",
			InnerField: "content",
		},
		&requestflag.InnerFlag[string]{
			Name:       "message-history.role",
			Usage:      "The role of the message sender",
			InnerField: "role",
		},
	},
	"transcription": {
		&requestflag.InnerFlag[string]{
			Name:       "transcription.api-key-ref",
			Usage:      "Integration secret identifier for the key the transcription provider is called with. Required with a community STT engine, whose key belongs to that engine. Also used for Azure transcription regions that require a customer-provided key.",
			InnerField: "api_key_ref",
		},
		&requestflag.InnerFlag[string]{
			Name:       "transcription.language",
			Usage:      "The language of the audio to be transcribed. If not set, or if set to `auto`, supported models will automatically detect the language. Supported and meaningful values depend on the selected transcription `model`. For `deepgram/flux`, supported values are: `auto` (Telnyx language detection controls the language hint), `multi` (no language hint), and language-specific hints `en`, `es`, `fr`, `de`, `hi`, `ru`, `pt`, `ja`, `it`, and `nl`. For `soniox/stt-rt-v4` and `soniox/stt-rt-v6`, `auto` omits the language hint and lets Soniox auto-detect; ISO 639-1 codes (e.g. `en`, `es`) bias detection toward that language. For `assemblyai/stt-3-7-realtime-agent` (and its legacy aliases `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and `assemblyai/universal-streaming`), `auto` (or unset) enables native multilingual code-switching; language codes (`en`, `es`, `de`, `fr`, `pt`, `it`, `tr`, `nl`, `sv`, `no`, `da`, `fi`, `hi`, `vi`, `ar`, `he`, `ja`, `zh`, `ur`, `ru`, `ko`, `ca`, `gl`, `ro`, `et`, `fa`, `yue`, `af`, `mr`, `zu`, `xh`, `nn`) bias the session to that language. For `humain/realtime`, supported values are `ar`, `en`, `codeswitch` (Arabic/English code-switching), and `auto` (resolves server-side to code-switching). Unlike other models, `humain/realtime` does not fall back to `auto` when `language` is omitted — omitting it applies `en` instead. For `reson8/turns`, supported values are `auto` (or unset) for automatic language detection, and the language codes `nl`, `en`, `fr`, `fy`, `de`, `it`, `pl`, `pt`, `es`, and `sv` to fix the transcription language. For `cohere/ar-stt`, supported values are `ar` and `en`; unlike other models, this model does not auto-detect and defaults to `ar` when `language` is omitted. For `speechmatics/linden-1`, there is no auto-detect; set a code from Speechmatics' Realtime language list (see `SpeechmaticsTranscriptionLanguage`); unset defaults to `en`, while an explicit `auto`, `auto_beta`, or `multi` is rejected (unlike `speechmatics/standard`, which defaults to `en`). For `fish/transcribe-stream-2`, supported values are `auto` (or unset) and `ar`, `cs`, `da`, `de`, `el`, `en`, `es`, `fa`, `fi`, `fr`, `hi`, `hu`, `id`, `it`, `ja`, `ko`, `mk`, `ms`, `nl`, `pl`, `pt`, `ro`, `ru`, `sv`, `th`, `tl`, `tr`, `vi`, `zh`; Fish Audio detects the language of each turn, so a code is validated but does not change recognition.",
			InnerField: "language",
		},
		&requestflag.InnerFlag[string]{
			Name:       "transcription.model",
			Usage:      "The speech to text model to be used by the voice assistant. Supported models include:\n\n- `deepgram/flux` (or `flux`) for live streaming turn-taking.\n- `deepgram/nova-3` and `deepgram/nova-2` for live streaming transcription.\n- `speechmatics/standard` and `speechmatics/enhanced` for live streaming transcription.\n- `speechmatics/linden-1` (preview, vendor-hosted) for live streaming transcription; no auto-detect, so set `language` from Speechmatics' Realtime language list (defaults to `en`).\n- `assemblyai/stt-3-7-realtime-agent` (AssemblyAI STT-3.7 Realtime Agent) for live streaming transcription. The legacy aliases `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and `assemblyai/universal-streaming` are still accepted and run the same STT-3.7 Realtime Agent model.\n- `xai/grok-stt` for live streaming transcription.\n- `soniox/stt-rt-v4` and `soniox/stt-rt-v6` for live streaming multilingual transcription with automatic language detection.\n- `nvidia/parakeet-v3` for multilingual transcription with automatic language detection.\n- `omi-health/omi-med-stt-v1` for English-only medical transcription (Parakeet-based).\n- `humain/realtime` for live streaming transcription with native Arabic and Arabic/English code-switching support.\n- `reson8/turns` for live streaming turn-based transcription of 10 European languages with automatic language detection.\n- `fish/transcribe-stream-2` for live streaming turn-based transcription with automatic language detection across 29 languages.\n- `cohere/ar-stt` for non-streaming Arabic and English transcription.\n- `azure/fast` and `azure/realtime`; Azure models require `region`, and unsupported regions require `api_key_ref`.\n- `google/latest_long` for non-streaming multilingual transcription.\n- `distil-whisper/distil-large-v2` for lower-latency English-only non-streaming transcription.\n- `openai/whisper-large-v3-turbo` for multilingual non-streaming transcription with automatic language detection.\n- Any other `model` is the name of a community STT engine published by another organization or registered by you (its default model is used), or `<engine>/<model>` for one of that engine's own models, called with your own key (`api_key_ref`, required). See [Community STT engines](/docs/voice/stt/community-engines).",
			InnerField: "model",
		},
	},
})

var callsActionsGatherUsingAudio = cli.Command{
	Name:        "gather-using-audio",
	Usage:       "Play an audio file on the call until the required DTMF signals are gathered to\nbuild interactive menus.",
	Description: "Play an audio file on the call until the required DTMF signals are gathered to\nbuild interactive menus.\n\nYou can pass a list of valid digits along with an 'invalid_audio_url', which\nwill be played back at the beginning of each prompt. Playback will be\ninterrupted when a DTMF signal is received. The\n`Answer command must be issued before the `gather_using_audio` command.\n\n**Expected Webhooks:**\n\n- `call.playback.started`\n- `call.playback.ended`\n- `call.dtmf.received` (you may receive many of these webhooks)\n- `call.gather.ended`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "audio-url",
			Usage:    "The URL of a file to be played back at the beginning of each prompt. The URL can point to either a WAV or MP3 file. media_name and audio_url cannot be used together in one request.",
			BodyPath: "audio_url",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[int64]{
			Name:     "inter-digit-timeout-millis",
			Usage:    "The number of milliseconds to wait for input between digits.",
			Default:  5000,
			BodyPath: "inter_digit_timeout_millis",
		},
		&requestflag.Flag[string]{
			Name:     "invalid-audio-url",
			Usage:    "The URL of a file to play when digits don't match the `valid_digits` parameter or the number of digits is not between `min` and `max`. The URL can point to either a WAV or MP3 file. invalid_media_name and invalid_audio_url cannot be used together in one request.",
			BodyPath: "invalid_audio_url",
		},
		&requestflag.Flag[string]{
			Name:     "invalid-media-name",
			Usage:    "The media_name of a file to be played back when digits don't match the `valid_digits` parameter or the number of digits is not between `min` and `max`. The media_name must point to a file previously uploaded to api.telnyx.com/v2/media by the same user/organization. The file must either be a WAV or MP3 file.",
			BodyPath: "invalid_media_name",
		},
		&requestflag.Flag[int64]{
			Name:     "maximum-digits",
			Usage:    "The maximum number of digits to fetch. This parameter has a maximum value of 128.",
			Default:  128,
			BodyPath: "maximum_digits",
		},
		&requestflag.Flag[int64]{
			Name:     "maximum-tries",
			Usage:    "The maximum number of times the file should be played if there is no input from the user on the call.",
			Default:  3,
			BodyPath: "maximum_tries",
		},
		&requestflag.Flag[string]{
			Name:     "media-name",
			Usage:    "The media_name of a file to be played back at the beginning of each prompt. The media_name must point to a file previously uploaded to api.telnyx.com/v2/media by the same user/organization. The file must either be a WAV or MP3 file.",
			BodyPath: "media_name",
		},
		&requestflag.Flag[int64]{
			Name:     "minimum-digits",
			Usage:    "The minimum number of digits to fetch. This parameter has a minimum value of 1.",
			Default:  1,
			BodyPath: "minimum_digits",
		},
		&requestflag.Flag[string]{
			Name:     "terminating-digit",
			Usage:    "The digit used to terminate input if fewer than `maximum_digits` digits have been gathered. Set to an empty string to disable the terminating digit entirely, so that a digit such as `#` can be collected as input per `valid_digits`.",
			Default:  "#",
			BodyPath: "terminating_digit",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-millis",
			Usage:    "The number of milliseconds to wait for a DTMF response after file playback ends before a replaying the sound file.",
			Default:  60000,
			BodyPath: "timeout_millis",
		},
		&requestflag.Flag[string]{
			Name:     "valid-digits",
			Usage:    "A list of all digits accepted as valid.",
			Default:  "0123456789#*",
			BodyPath: "valid_digits",
		},
	},
	Action:          handleCallsActionsGatherUsingAudio,
	HideHelpCommand: true,
}

var callsActionsGatherUsingSpeak = cli.Command{
	Name:        "gather-using-speak",
	Usage:       "Convert text to speech and play it on the call until the required DTMF signals\nare gathered to build interactive menus.",
	Description: "Convert text to speech and play it on the call until the required DTMF signals\nare gathered to build interactive menus.\n\nYou can pass a list of valid digits along with an 'invalid_payload', which will\nbe played back at the beginning of each prompt. Speech will be interrupted when\na DTMF signal is received. The `Answer` command must be issued before the\n`gather_using_speak` command.\n\n**Expected Webhooks:**\n\n- `call.dtmf.received` (you may receive many of these webhooks)\n- `call.gather.ended`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "payload",
			Usage:    "The text or SSML to be converted into speech. There is a 3,000 character limit.",
			Required: true,
			BodyPath: "payload",
		},
		&requestflag.Flag[string]{
			Name:     "voice",
			Usage:    "Specifies the voice used in speech synthesis.\n\n- Define voices using the format `<Provider>.<Model>.<VoiceId>`. Specifying only the provider will give default values for voice_id and model_id.\n\n **Supported Providers:**\n- **AWS:** Use `AWS.Polly.<VoiceId>` (e.g., `AWS.Polly.Joanna`). For neural voices, which provide more realistic, human-like speech, append `-Neural` to the `VoiceId` (e.g., `AWS.Polly.Joanna-Neural`). Check the [available voices](https://docs.aws.amazon.com/polly/latest/dg/available-voices.html) for compatibility.\n- **Azure:** Use `Azure.<VoiceId>` (e.g., `Azure.en-CA-ClaraNeural`, `Azure.en-US-BrianMultilingualNeural`, `Azure.en-US-Ava:DragonHDLatestNeural`). For a complete list of voices, go to [Azure Voice Gallery](https://speech.microsoft.com/portal/voicegallery). Use `voice_settings` to configure custom deployments, regions, or API keys.\n- **ElevenLabs:** Use `ElevenLabs.<ModelId>.<VoiceId>` (e.g., `ElevenLabs.eleven_multilingual_v2.21m00Tcm4TlvDq8ikWAM`). The `ModelId` part is optional. To use ElevenLabs, you must provide your ElevenLabs API key as an integration identifier secret in `\"voice_settings\": {\"api_key_ref\": \"<secret_identifier>\"}`. See [integration secrets documentation](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret) for details. Check [available voices](https://elevenlabs.io/docs/api-reference/get-voices).\n- **Telnyx:** Use `Telnyx.<model_id>.<voice_id>` (e.g., `Telnyx.KokoroTTS.af`). Use `voice_settings` to configure voice_speed and other synthesis parameters. `Bayan` provides Arabic (multiple dialects) and English voices (e.g., `Telnyx.Bayan.Ahmed`, `Telnyx.Bayan.Amanda`). `Sukhan` provides Urdu voices (e.g., `Telnyx.Sukhan.urdu-professor`); `voice_speed` is not supported.\n- **Minimax:** Use `Minimax.<ModelId>.<VoiceId>` (e.g., `Minimax.speech-02-hd.Wise_Woman`). Supported models: `speech-02-turbo`, `speech-02-hd`, `speech-2.6-turbo`, `speech-2.8-turbo`. Use `voice_settings` to configure speed, volume, pitch, and language_boost.\n- **Resemble:** Use `Resemble.<ModelId>.<VoiceId>` (e.g., `Resemble.Turbo.Aaron_en-US`). Supported models: `Pro`, `Turbo`, `Urdu`. `<VoiceId>` is a stock voice name or the ID of a Resemble voice clone. Use `voice_settings` to configure precision, sample_rate, and format.\n- **Inworld:** Use `Inworld.<ModelId>.<VoiceId>` (e.g., `Inworld.Mini.Loretta`, `Inworld.Max.Oliver`, `Inworld.TTS2.Loretta`). Supported models: `Mini`, `Max`, `TTS2`. Use `voice_settings` to configure `delivery_mode` (`STABLE`, `BALANCED`, `CREATIVE`), supported by `TTS2` only.\n- **Fish Audio:** Use `FishAudio.<ModelId>.<VoiceId>` (e.g., `FishAudio.s2.1-pro.<reference_id>`). Supported models: `s3-pro`, `s2.1-pro`, `s2-pro`. `VoiceId` is a Fish Voice-Library reference ID.\n- **Soniox:** Use `Soniox.<ModelId>.<VoiceId>` (e.g., `Soniox.tts-rt-v2.Emma`). Supported model: `tts-rt-v2`. Browse the catalog via the [Voices API](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices). Every voice speaks all supported languages; set `language` to the two-letter ISO 639-1 code of the text, for example `it`. SSML is not supported. Use `voice_settings` to configure `speed` (0.7 to 1.3) and `reduce_silence`.\n- **xAI:** Use `xAI.<VoiceId>` (e.g., `xAI.eve`). Available voices: `eve`, `ara`, `rex`, `sal`, `leo`.\n- **Humain:** Use `Humain.<VoiceId>` (e.g., `Humain.sara-ar`). Available voices: `sara-en`, `abdulaziz-en`, `sara-ar`, `abdulaziz-ar`, `nourah-ar`, `abdullah-ar`. Native Arabic (Saudi dialect) and English voices only — no `ModelId` segment.\n\nFor service_level basic, you may define the gender of the speaker (male or female).",
			Required: true,
			BodyPath: "voice",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[int64]{
			Name:     "inter-digit-timeout-millis",
			Usage:    "The number of milliseconds to wait for input between digits.",
			Default:  5000,
			BodyPath: "inter_digit_timeout_millis",
		},
		&requestflag.Flag[string]{
			Name:     "invalid-payload",
			Usage:    "The text or SSML to be converted into speech when digits don't match the `valid_digits` parameter or the number of digits is not between `min` and `max`. There is a 3,000 character limit.",
			BodyPath: "invalid_payload",
		},
		&requestflag.Flag[string]{
			Name:     "language",
			Usage:    "The language you want spoken. This parameter is ignored when a `Polly.*` voice is specified.",
			BodyPath: "language",
		},
		&requestflag.Flag[int64]{
			Name:     "maximum-digits",
			Usage:    "The maximum number of digits to fetch. This parameter has a maximum value of 128.",
			Default:  128,
			BodyPath: "maximum_digits",
		},
		&requestflag.Flag[int64]{
			Name:     "maximum-tries",
			Usage:    "The maximum number of times that a file should be played back if there is no input from the user on the call.",
			Default:  3,
			BodyPath: "maximum_tries",
		},
		&requestflag.Flag[int64]{
			Name:     "minimum-digits",
			Usage:    "The minimum number of digits to fetch. This parameter has a minimum value of 1.",
			Default:  1,
			BodyPath: "minimum_digits",
		},
		&requestflag.Flag[string]{
			Name:     "payload-type",
			Usage:    "The type of the provided payload. The payload can either be plain text, or Speech Synthesis Markup Language (SSML).",
			Default:  "text",
			BodyPath: "payload_type",
		},
		&requestflag.Flag[string]{
			Name:     "service-level",
			Usage:    "This parameter impacts speech quality, language options and payload types. When using `basic`, only the `en-US` language and payload type `text` are allowed.",
			Default:  "premium",
			BodyPath: "service_level",
		},
		&requestflag.Flag[string]{
			Name:     "terminating-digit",
			Usage:    "The digit used to terminate input if fewer than `maximum_digits` digits have been gathered. Set to an empty string to disable the terminating digit entirely, so that a digit such as `#` can be collected as input per `valid_digits`.",
			Default:  "#",
			BodyPath: "terminating_digit",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-millis",
			Usage:    "The number of milliseconds to wait for a DTMF response after speak ends before a replaying the sound file.",
			Default:  60000,
			BodyPath: "timeout_millis",
		},
		&requestflag.Flag[string]{
			Name:     "valid-digits",
			Usage:    "A list of all digits accepted as valid.",
			Default:  "0123456789#*",
			BodyPath: "valid_digits",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "voice-settings",
			Usage:    "The settings associated with the voice selected",
			BodyPath: "voice_settings",
		},
	},
	Action:          handleCallsActionsGatherUsingSpeak,
	HideHelpCommand: true,
}

var callsActionsHangup = requestflag.WithInnerFlags(cli.Command{
	Name:        "hangup",
	Usage:       "Hang up the call.",
	Description: "Hang up the call.\n\n**Expected Webhooks:**\n\n- `call.hangup`\n- `call.recording.saved`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "custom-header",
			Usage:    "Custom headers to be added to the SIP BYE message.",
			BodyPath: "custom_headers",
		},
		&requestflag.Flag[string]{
			Name:     "reason",
			Usage:    "Text for the SIP `Reason` header (RFC 3326) sent when cancelling an unanswered outbound leg. The SIP CANCEL carries `Reason: SIP;cause=200;text=\"<reason>\"`; phones such as Poly and Yealink use it to suppress the missed-call entry for a call answered elsewhere. Has no effect on an answered leg or an inbound leg. A hangup sent before the leg's `call.initiated` webhook still hangs up the leg, but without the `Reason` header. Must not contain `\"`, `\\`, control characters, or characters outside the Basic Multilingual Plane (such as emoji); invalid values are rejected with a 422.",
			BodyPath: "reason",
		},
	},
	Action:          handleCallsActionsHangup,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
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
})

var callsActionsJoinAIAssistant = requestflag.WithInnerFlags(cli.Command{
	Name:        "join-ai-assistant",
	Usage:       "Add a participant to an existing AI assistant conversation. Use this command to\nbring an additional call leg into a running AI conversation.",
	Description: "Add a participant to an existing AI assistant conversation. Use this command to\nbring an additional call leg into a running AI conversation.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "conversation-id",
			Usage:    "The ID of the AI assistant conversation to join.",
			Required: true,
			BodyPath: "conversation_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "participant",
			Required: true,
			BodyPath: "participant",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
	},
	Action:          handleCallsActionsJoinAIAssistant,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"participant": {
		&requestflag.InnerFlag[string]{
			Name:       "participant.id",
			Usage:      "The call_control_id of the participant to add to the conversation.",
			InnerField: "id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "participant.role",
			Usage:      "The role of the participant in the conversation.",
			InnerField: "role",
		},
		&requestflag.InnerFlag[string]{
			Name:       "participant.name",
			Usage:      "Display name for the participant.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "participant.on-hangup",
			Usage:      "Determines what happens to the conversation when this participant hangs up.",
			InnerField: "on_hangup",
		},
	},
})

var callsActionsLeaveQueue = cli.Command{
	Name:        "leave-queue",
	Usage:       "Removes the call from the queue it is currently waiting in. The call remains\nactive and can be directed with further call commands.",
	Description: "Removes the call from the queue it is currently waiting in. The call remains\nactive and can be directed with further call commands.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
	},
	Action:          handleCallsActionsLeaveQueue,
	HideHelpCommand: true,
}

var callsActionsPauseRecording = cli.Command{
	Name:        "pause-recording",
	Usage:       "Pause recording the call. Recording can be resumed via Resume recording command.",
	Description: "Pause recording the call. Recording can be resumed via Resume recording command.\n\n**Expected Webhooks:**\n\nThere are no webhooks associated with this command.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "recording-id",
			Usage:    "Uniquely identifies the resource.",
			BodyPath: "recording_id",
		},
	},
	Action:          handleCallsActionsPauseRecording,
	HideHelpCommand: true,
}

var callsActionsPay = requestflag.WithInnerFlags(cli.Command{
	Name:        "pay",
	Usage:       "Collect payment details from the caller using DTMF and either charge or tokenize\nthe payment method through a configured Pay connector. Pay pauses active call\nrecordings while sensitive payment details are collected.",
	Description: "Collect payment details from the caller using DTMF and either charge or tokenize\nthe payment method through a configured Pay connector. Pay pauses active call\nrecordings while sensitive payment details are collected.\n\nWhen `payment_token` is supplied, the DTMF collection steps are skipped and the\nexisting token is sent to the connector.\n\n**Expected Webhooks:**\n\n- `call.payment.progress`\n- `call.payment.completed`\n- `call.speak.failed` (only when a prompt cannot be played)\n\n**Test mode card numbers:** `4111111111111111` (Visa), `5555555555554444`\n(Mastercard), `378282246310005` (American Express), `6011111111111117`\n(Discover), `3065930009020004` (Diners Club), `3566002020360505` (JCB),\n`6200000000000005` (UnionPay), and `6771798021000008` (Maestro). Test-mode\nconnectors reject other card numbers before contacting the configured processor.\nThe UnionPay and Maestro numbers are accepted for processor testing, but Pay\ncurrently does not emit a card type for them.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[float64]{
			Name:     "amount",
			Usage:    "Amount to charge. Required when `transaction_type` is `charge`.",
			BodyPath: "amount",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Base64-encoded state included in subsequent webhooks.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Idempotency key for the command. Telnyx ignores a duplicate command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "connector-name",
			Usage:    "Name of the Pay connector used to process the transaction.",
			Default:  "Default",
			BodyPath: "connector_name",
		},
		&requestflag.Flag[string]{
			Name:     "currency",
			Usage:    "ISO 4217 alphabetic currency code for the transaction, in upper or lower case. Pay accepts every code in ISO 4217 List One, including fund codes, except codes without a minor unit (precious metals, SDR, bond-market units, `XTS`, and `XXX`). Pay does not check whether the payment processor supports the currency; the processor rejects unsupported currencies.",
			Default:  "USD",
			BodyPath: "currency",
		},
		&requestflag.Flag[string]{
			Name:     "description",
			Usage:    "Optional description forwarded with the payment transaction.",
			BodyPath: "description",
		},
		&requestflag.Flag[int64]{
			Name:     "inter-digit-timeout-millis",
			Usage:    "Time in milliseconds to wait between consecutive DTMF digits.",
			Default:  5000,
			BodyPath: "inter_digit_timeout_millis",
		},
		&requestflag.Flag[string]{
			Name:     "language",
			Usage:    "Language used for payment prompts.",
			Default:  "en-US",
			BodyPath: "language",
		},
		&requestflag.Flag[int64]{
			Name:     "max-attempts",
			Usage:    "Maximum number of attempts for each payment collection step.",
			Default:  3,
			BodyPath: "max_attempts",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "metadata",
			Usage:    "Metadata forwarded to the Pay connector.",
			BodyPath: "metadata",
		},
		&requestflag.Flag[int64]{
			Name:     "min-postal-code-length",
			Usage:    "Minimum number of digits the caller must enter when collecting a credit-card billing postal code. Applies only when `postal_code` is `true` or `\"true\"` and no `payment_token` is supplied. The default is 1. The maximum number of digits collected is the greater of 10 and this value. This does not validate the length of a postal code supplied directly in `postal_code`.",
			Default:  1,
			BodyPath: "min_postal_code_length",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "parameters",
			Usage:    "Additional parameters forwarded to the Pay connector.",
			BodyPath: "parameters",
		},
		&requestflag.Flag[string]{
			Name:     "payment-method",
			Usage:    "Payment method to collect.",
			Default:  "credit-card",
			BodyPath: "payment_method",
		},
		&requestflag.Flag[string]{
			Name:     "payment-token",
			Usage:    "Existing payment token. When supplied, payment-detail collection is skipped.",
			BodyPath: "payment_token",
		},
		&requestflag.Flag[any]{
			Name:     "postal-code",
			Usage:    "Controls billing postal code collection for credit-card payments when no `payment_token` is supplied. Set to `true` or the string `\"true\"` (the default) to prompt the caller for a postal code. Set to `false` or the string `\"false\"` to skip the postal code prompt without supplying a postal code to the payment connector. Supply any other non-empty string, such as `\"90210\"`, to use that postal code without prompting. Empty or whitespace-only strings are rejected. This option does not affect ACH debit payments or payments using an existing token.",
			Default:  "true",
			BodyPath: "postal_code",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "prompts",
			Usage:    "Custom text-to-speech prompts keyed by payment collection step.",
			BodyPath: "prompts",
		},
		&requestflag.Flag[string]{
			Name:     "service-level",
			Usage:    "Speech synthesis service level used for payment prompts. Pay defaults to `premium`.",
			Default:  "premium",
			BodyPath: "service_level",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-millis",
			Usage:    "Time in milliseconds to wait for DTMF input for each collection step.",
			Default:  5000,
			BodyPath: "timeout_millis",
		},
		&requestflag.Flag[string]{
			Name:     "transaction-type",
			Usage:    "Transaction to perform. If omitted, Pay infers `tokenize` when `amount` is absent or zero and `charge` when `amount` is positive.",
			BodyPath: "transaction_type",
		},
		&requestflag.Flag[[]string]{
			Name:     "valid-card-type",
			Usage:    "Restricts accepted card numbers to the listed card types. When the caller enters a card number that does not match one of the listed types, Pay treats the input as invalid and re-prompts for the card number. Cannot be used together with `payment_token`.",
			BodyPath: "valid_card_types",
		},
		&requestflag.Flag[string]{
			Name:     "voice",
			Usage:    "Voice used for payment prompts. Accepts `male`, `female`, or a provider voice in `<Provider>.<Model>.<VoiceId>` format, for example `AWS.Polly.Joanna`, `Telnyx.KokoroTTS.af`, or `ElevenLabs.eleven_flash_v2_5.<voice_id>`. ElevenLabs voices, including cloned and library voices referenced by their ElevenLabs voice ID, require `voice_settings.api_key_ref`. The voice is used for every prompt in the Pay session, including custom `prompts`. Community TTS voices are not supported for Pay prompts.",
			Default:  "female",
			BodyPath: "voice",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "voice-settings",
			Usage:    "Provider credentials for the prompt `voice`. Pay uses only `api_key_ref` and ignores every other key. Required for ElevenLabs voices.",
			BodyPath: "voice_settings",
		},
	},
	Action:          handleCallsActionsPay,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"prompts": {
		&requestflag.InnerFlag[any]{
			Name:       "prompts.bank-account-number",
			Usage:      "A default prompt string or an ordered list of qualified prompts.",
			InnerField: "bank-account-number",
		},
		&requestflag.InnerFlag[any]{
			Name:       "prompts.bank-routing-number",
			Usage:      "A default prompt string or an ordered list of qualified prompts.",
			InnerField: "bank-routing-number",
		},
		&requestflag.InnerFlag[any]{
			Name:       "prompts.expiration-date",
			Usage:      "A default prompt string or an ordered list of qualified prompts.",
			InnerField: "expiration-date",
		},
		&requestflag.InnerFlag[any]{
			Name:       "prompts.payment-card-number",
			Usage:      "A default prompt string or an ordered list of qualified prompts.",
			InnerField: "payment-card-number",
		},
		&requestflag.InnerFlag[any]{
			Name:       "prompts.postal-code",
			Usage:      "A default prompt string or an ordered list of qualified prompts.",
			InnerField: "postal-code",
		},
		&requestflag.InnerFlag[any]{
			Name:       "prompts.security-code",
			Usage:      "A default prompt string or an ordered list of qualified prompts.",
			InnerField: "security-code",
		},
	},
	"voice-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "voice-settings.api-key-ref",
			Usage:      "The `identifier` of an [integration secret](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret) that holds the ElevenLabs API key. The key must belong to a workspace on the global ElevenLabs API; keys from ElevenLabs data-residency workspaces are not supported for Pay prompts.",
			InnerField: "api_key_ref",
		},
	},
})

var callsActionsRefer = requestflag.WithInnerFlags(cli.Command{
	Name:        "refer",
	Usage:       "Initiate a SIP Refer on a Call Control call. You can initiate a SIP Refer at any\npoint in the duration of a call.",
	Description: "Initiate a SIP Refer on a Call Control call. You can initiate a SIP Refer at any\npoint in the duration of a call.\n\n**Expected Webhooks:**\n\n- `call.refer.started`\n- `call.refer.completed`\n- `call.refer.failed`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "sip-address",
			Usage:    "The SIP URI to which the call will be referred to.",
			Required: true,
			BodyPath: "sip_address",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid execution of duplicate commands. Telnyx will ignore subsequent commands with the same `command_id` as one that has already been executed.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "custom-header",
			Usage:    "Custom headers to be added to the SIP INVITE.",
			BodyPath: "custom_headers",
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
			Usage:    "SIP headers to be added to the request. Currently only User-to-User header is supported.",
			BodyPath: "sip_headers",
		},
	},
	Action:          handleCallsActionsRefer,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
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
})

var callsActionsReject = cli.Command{
	Name:        "reject",
	Usage:       "Reject an incoming call.",
	Description: "Reject an incoming call.\n\n**Expected Webhooks:**\n\n- `call.hangup`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "cause",
			Usage:    "Cause for call rejection. The cause sets the SIP response the caller receives: `USER_BUSY` sends 486 User Busy, `CALL_REJECTED` sends 603 Decline, `NOT_FOUND` sends 404 Not Found, and `TEMPORARILY_UNAVAILABLE` sends 480 Temporarily Unavailable.",
			Required: true,
			BodyPath: "cause",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
	},
	Action:          handleCallsActionsReject,
	HideHelpCommand: true,
}

var callsActionsResumeRecording = cli.Command{
	Name:        "resume-recording",
	Usage:       "Resume recording the call.",
	Description: "Resume recording the call.\n\n**Expected Webhooks:**\n\nThere are no webhooks associated with this command.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "recording-id",
			Usage:    "Uniquely identifies the resource.",
			BodyPath: "recording_id",
		},
	},
	Action:          handleCallsActionsResumeRecording,
	HideHelpCommand: true,
}

var callsActionsSendDtmf = cli.Command{
	Name:        "send-dtmf",
	Usage:       "Sends DTMF tones from this leg. DTMF tones will be heard by the other end of the\ncall.",
	Description: "Sends DTMF tones from this leg. DTMF tones will be heard by the other end of the\ncall.\n\n**Expected Webhooks:**\n\nThere are no webhooks associated with this command.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "digits",
			Usage:    "DTMF digits to send. Valid digits are 0-9, A-D, *, and #. Pauses can be added using w (0.5s) and W (1s).",
			Required: true,
			BodyPath: "digits",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[int64]{
			Name:     "duration-millis",
			Usage:    "Specifies for how many milliseconds each digit will be played in the audio stream. Ranges from 100 to 500ms",
			Default:  250,
			BodyPath: "duration_millis",
		},
	},
	Action:          handleCallsActionsSendDtmf,
	HideHelpCommand: true,
}

var callsActionsSendSipInfo = cli.Command{
	Name:        "send-sip-info",
	Usage:       "Sends SIP info from this leg.",
	Description: "Sends SIP info from this leg.\n\n**Expected Webhooks:**\n\n- `call.sip_info.received` (to be received on the target call leg)",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "body",
			Usage:    "Content of the SIP INFO",
			Required: true,
			BodyPath: "body",
		},
		&requestflag.Flag[string]{
			Name:     "content-type",
			Usage:    "Content type of the INFO body. Must be MIME type compliant. There is a 1,400 bytes limit",
			Required: true,
			BodyPath: "content_type",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
	},
	Action:          handleCallsActionsSendSipInfo,
	HideHelpCommand: true,
}

var callsActionsSpeak = cli.Command{
	Name:        "speak",
	Usage:       "Convert text to speech and play it back on the call. If multiple speak text\ncommands are issued consecutively, the audio files will be placed in a queue\nawaiting playback.",
	Description: "Convert text to speech and play it back on the call. If multiple speak text\ncommands are issued consecutively, the audio files will be placed in a queue\nawaiting playback.\n\n**Expected Webhooks:**\n\n- `call.speak.started`\n- `call.speak.ended`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "payload",
			Usage:    "The text or SSML to be converted into speech. There is a 3,000 character limit.",
			Required: true,
			BodyPath: "payload",
		},
		&requestflag.Flag[string]{
			Name:     "voice",
			Usage:    "Specifies the voice used in speech synthesis.\n\n- Define voices using the format `<Provider>.<Model>.<VoiceId>`. Specifying only the provider will give default values for voice_id and model_id.\n\n **Supported Providers:**\n- **AWS:** Use `AWS.Polly.<VoiceId>` (e.g., `AWS.Polly.Joanna`). For neural voices, which provide more realistic, human-like speech, append `-Neural` to the `VoiceId` (e.g., `AWS.Polly.Joanna-Neural`). Check the [available voices](https://docs.aws.amazon.com/polly/latest/dg/available-voices.html) for compatibility.\n- **Azure:** Use `Azure.<VoiceId>` (e.g., `Azure.en-CA-ClaraNeural`, `Azure.en-US-BrianMultilingualNeural`, `Azure.en-US-Ava:DragonHDLatestNeural`). For a complete list of voices, go to [Azure Voice Gallery](https://speech.microsoft.com/portal/voicegallery). Use `voice_settings` to configure custom deployments, regions, or API keys.\n- **ElevenLabs:** Use `ElevenLabs.<ModelId>.<VoiceId>` (e.g., `ElevenLabs.eleven_multilingual_v2.21m00Tcm4TlvDq8ikWAM`). The `ModelId` part is optional. To use ElevenLabs, you must provide your ElevenLabs API key as an integration identifier secret in `\"voice_settings\": {\"api_key_ref\": \"<secret_identifier>\"}`. See [integration secrets documentation](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret) for details. Check [available voices](https://elevenlabs.io/docs/api-reference/get-voices).\n- **Telnyx:** Use `Telnyx.<model_id>.<voice_id>` (e.g., `Telnyx.KokoroTTS.af`). Use `voice_settings` to configure voice_speed and other synthesis parameters. `Bayan` provides Arabic (multiple dialects) and English voices (e.g., `Telnyx.Bayan.Ahmed`, `Telnyx.Bayan.Amanda`). `Sukhan` provides Urdu voices (e.g., `Telnyx.Sukhan.urdu-professor`); `voice_speed` is not supported.\n- **Minimax:** Use `Minimax.<ModelId>.<VoiceId>` (e.g., `Minimax.speech-02-hd.Wise_Woman`). Supported models: `speech-02-turbo`, `speech-02-hd`, `speech-2.6-turbo`, `speech-2.8-turbo`. Use `voice_settings` to configure speed, volume, pitch, and language_boost.\n- **Resemble:** Use `Resemble.<ModelId>.<VoiceId>` (e.g., `Resemble.Turbo.Aaron_en-US`). Supported models: `Pro`, `Turbo`, `Urdu`. `<VoiceId>` is a stock voice name or the ID of a Resemble voice clone. Use `voice_settings` to configure precision, sample_rate, and format.\n- **Inworld:** Use `Inworld.<ModelId>.<VoiceId>` (e.g., `Inworld.Mini.Loretta`, `Inworld.Max.Oliver`, `Inworld.TTS2.Loretta`). Supported models: `Mini`, `Max`, `TTS2`. Use `voice_settings` to configure `delivery_mode` (`STABLE`, `BALANCED`, `CREATIVE`), supported by `TTS2` only.\n- **Fish Audio:** Use `FishAudio.<ModelId>.<VoiceId>` (e.g., `FishAudio.s2.1-pro.<reference_id>`). Supported models: `s3-pro`, `s2.1-pro`, `s2-pro`. `VoiceId` is a Fish Voice-Library reference ID.\n- **Soniox:** Use `Soniox.<ModelId>.<VoiceId>` (e.g., `Soniox.tts-rt-v2.Emma`). Supported model: `tts-rt-v2`. Browse the catalog via the [Voices API](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices). Every voice speaks all supported languages; set `language` to the two-letter ISO 639-1 code of the text, for example `it`. SSML is not supported. Use `voice_settings` to configure `speed` (0.7 to 1.3) and `reduce_silence`.\n- **xAI:** Use `xAI.<VoiceId>` (e.g., `xAI.eve`). Available voices: `eve`, `ara`, `rex`, `sal`, `leo`.\n- **Humain:** Use `Humain.<VoiceId>` (e.g., `Humain.sara-ar`). Available voices: `sara-en`, `abdulaziz-en`, `sara-ar`, `abdulaziz-ar`, `nourah-ar`, `abdullah-ar`. Native Arabic (Saudi dialect) and English voices only — no `ModelId` segment.\n\nFor service_level basic, you may define the gender of the speaker (male or female).",
			Required: true,
			BodyPath: "voice",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "language",
			Usage:    "The language you want spoken. This parameter is ignored when a `Polly.*` voice is specified.",
			BodyPath: "language",
		},
		&requestflag.Flag[any]{
			Name:     "loop",
			BodyPath: "loop",
		},
		&requestflag.Flag[string]{
			Name:     "payload-type",
			Usage:    "The type of the provided payload. The payload can either be plain text, or Speech Synthesis Markup Language (SSML).",
			Default:  "text",
			BodyPath: "payload_type",
		},
		&requestflag.Flag[string]{
			Name:     "service-level",
			Usage:    "This parameter impacts speech quality, language options and payload types. When using `basic`, only the `en-US` language and payload type `text` are allowed.",
			Default:  "premium",
			BodyPath: "service_level",
		},
		&requestflag.Flag[string]{
			Name:     "stop",
			Usage:    "When specified, it stops the current audio being played. Specify `current` to stop the current audio being played, and to play the next file in the queue. Specify `all` to stop the current audio file being played and to also clear all audio files from the queue.",
			BodyPath: "stop",
		},
		&requestflag.Flag[string]{
			Name:     "target-legs",
			Usage:    "Specifies which legs of the call should receive the spoken audio.",
			Default:  "self",
			BodyPath: "target_legs",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "voice-settings",
			Usage:    "The settings associated with the voice selected",
			BodyPath: "voice_settings",
		},
	},
	Action:          handleCallsActionsSpeak,
	HideHelpCommand: true,
}

var callsActionsStartAIAssistant = requestflag.WithInnerFlags(cli.Command{
	Name:        "start-ai-assistant",
	Usage:       "Start an AI assistant on the call.",
	Description: "Start an AI assistant on the call.\n\n**Expected Webhooks:**\n\n- [`call.conversation.created`](/api-reference/callbacks/call-conversation-created)\n  includes `conversation_id` during startup\n- `call.conversation.ended`\n- `call.conversation_insights.generated`\n- [`call.conversation.messages_added`](/api-reference/callbacks/call-conversation-messages-added)\n  (if the assistant has `telephony_settings.send_conversation_message_events`\n  enabled)\n- `call.ai_gather.message_history_updated` (if `send_message_history_updates` is\n  set to `true`, or the assistant has\n  `telephony_settings.send_message_history_updates` enabled)",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "assistant",
			Usage:    "AI Assistant configuration and per-call overrides. All fields except `id` are optional. Omitted assistant fields use the stored configuration. Supplied `voice_settings` and `transcription` objects replace their stored objects rather than merging individual settings; include every setting you want to retain. `dynamic_variables` are merged, with request values taking precedence.",
			BodyPath: "assistant",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "greeting",
			Usage:    "Text that will be played when the assistant starts, if none then nothing will be played when the assistant starts. The greeting can be text for any voice or SSML for `AWS.Polly.<voice_id>` voices. There is a 3,000 character limit.",
			BodyPath: "greeting",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "interruption-settings",
			Usage:    "Settings for handling user interruptions during assistant speech",
			BodyPath: "interruption_settings",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "message-history",
			Usage:    "A list of messages to seed the conversation history before the assistant starts. Follows the same message format as the `ai_assistant_add_messages` command.",
			Default:  []map[string]any{},
			BodyPath: "message_history",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "participant",
			Usage:    "A list of participants to add to the conversation when it starts.",
			Default:  []map[string]any{},
			BodyPath: "participants",
		},
		&requestflag.Flag[bool]{
			Name:     "send-message-history-updates",
			Usage:    "When `true`, a `call.ai_gather.message_history_updated` webhook carrying the full message history is sent each time the conversation message history is updated. The assistant's own `telephony_settings.send_message_history_updates` overrides this value when it is set.",
			Default:  false,
			BodyPath: "send_message_history_updates",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "transcription",
			Usage:    "The settings associated with speech to text for the voice assistant. This is only relevant if the assistant uses a text-to-text language model. Any assistant using a model with native audio support (e.g. `fixie-ai/ultravox-v0_4`) will ignore this field.",
			BodyPath: "transcription",
		},
	},
	Action:          handleCallsActionsStartAIAssistant,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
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
	"interruption-settings": {
		&requestflag.InnerFlag[bool]{
			Name:       "interruption-settings.enable",
			Usage:      "When true, allows users to interrupt the assistant while speaking",
			InnerField: "enable",
		},
	},
	"participant": {
		&requestflag.InnerFlag[string]{
			Name:       "participant.id",
			Usage:      "The call_control_id of the participant to add to the conversation.",
			InnerField: "id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "participant.role",
			Usage:      "The role of the participant in the conversation.",
			InnerField: "role",
		},
		&requestflag.InnerFlag[string]{
			Name:       "participant.name",
			Usage:      "Display name for the participant.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "participant.on-hangup",
			Usage:      "Determines what happens to the conversation when this participant hangs up.",
			InnerField: "on_hangup",
		},
	},
	"transcription": {
		&requestflag.InnerFlag[string]{
			Name:       "transcription.api-key-ref",
			Usage:      "Integration secret identifier for the key the transcription provider is called with. Required with a community STT engine, whose key belongs to that engine. Also used for Azure transcription regions that require a customer-provided key.",
			InnerField: "api_key_ref",
		},
		&requestflag.InnerFlag[string]{
			Name:       "transcription.language",
			Usage:      "The language of the audio to be transcribed. If not set, or if set to `auto`, supported models will automatically detect the language. Supported and meaningful values depend on the selected transcription `model`. For `deepgram/flux`, supported values are: `auto` (Telnyx language detection controls the language hint), `multi` (no language hint), and language-specific hints `en`, `es`, `fr`, `de`, `hi`, `ru`, `pt`, `ja`, `it`, and `nl`. For `soniox/stt-rt-v4` and `soniox/stt-rt-v6`, `auto` omits the language hint and lets Soniox auto-detect; ISO 639-1 codes (e.g. `en`, `es`) bias detection toward that language. For `assemblyai/stt-3-7-realtime-agent` (and its legacy aliases `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and `assemblyai/universal-streaming`), `auto` (or unset) enables native multilingual code-switching; language codes (`en`, `es`, `de`, `fr`, `pt`, `it`, `tr`, `nl`, `sv`, `no`, `da`, `fi`, `hi`, `vi`, `ar`, `he`, `ja`, `zh`, `ur`, `ru`, `ko`, `ca`, `gl`, `ro`, `et`, `fa`, `yue`, `af`, `mr`, `zu`, `xh`, `nn`) bias the session to that language. For `humain/realtime`, supported values are `ar`, `en`, `codeswitch` (Arabic/English code-switching), and `auto` (resolves server-side to code-switching). Unlike other models, `humain/realtime` does not fall back to `auto` when `language` is omitted — omitting it applies `en` instead. For `reson8/turns`, supported values are `auto` (or unset) for automatic language detection, and the language codes `nl`, `en`, `fr`, `fy`, `de`, `it`, `pl`, `pt`, `es`, and `sv` to fix the transcription language. For `cohere/ar-stt`, supported values are `ar` and `en`; unlike other models, this model does not auto-detect and defaults to `ar` when `language` is omitted. For `speechmatics/linden-1`, there is no auto-detect; set a code from Speechmatics' Realtime language list (see `SpeechmaticsTranscriptionLanguage`); unset defaults to `en`, while an explicit `auto`, `auto_beta`, or `multi` is rejected (unlike `speechmatics/standard`, which defaults to `en`). For `fish/transcribe-stream-2`, supported values are `auto` (or unset) and `ar`, `cs`, `da`, `de`, `el`, `en`, `es`, `fa`, `fi`, `fr`, `hi`, `hu`, `id`, `it`, `ja`, `ko`, `mk`, `ms`, `nl`, `pl`, `pt`, `ro`, `ru`, `sv`, `th`, `tl`, `tr`, `vi`, `zh`; Fish Audio detects the language of each turn, so a code is validated but does not change recognition.",
			InnerField: "language",
		},
		&requestflag.InnerFlag[string]{
			Name:       "transcription.model",
			Usage:      "The speech to text model to be used by the voice assistant. Supported models include:\n\n- `deepgram/flux` (or `flux`) for live streaming turn-taking.\n- `deepgram/nova-3` and `deepgram/nova-2` for live streaming transcription.\n- `speechmatics/standard` and `speechmatics/enhanced` for live streaming transcription.\n- `speechmatics/linden-1` (preview, vendor-hosted) for live streaming transcription; no auto-detect, so set `language` from Speechmatics' Realtime language list (defaults to `en`).\n- `assemblyai/stt-3-7-realtime-agent` (AssemblyAI STT-3.7 Realtime Agent) for live streaming transcription. The legacy aliases `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and `assemblyai/universal-streaming` are still accepted and run the same STT-3.7 Realtime Agent model.\n- `xai/grok-stt` for live streaming transcription.\n- `soniox/stt-rt-v4` and `soniox/stt-rt-v6` for live streaming multilingual transcription with automatic language detection.\n- `nvidia/parakeet-v3` for multilingual transcription with automatic language detection.\n- `omi-health/omi-med-stt-v1` for English-only medical transcription (Parakeet-based).\n- `humain/realtime` for live streaming transcription with native Arabic and Arabic/English code-switching support.\n- `reson8/turns` for live streaming turn-based transcription of 10 European languages with automatic language detection.\n- `fish/transcribe-stream-2` for live streaming turn-based transcription with automatic language detection across 29 languages.\n- `cohere/ar-stt` for non-streaming Arabic and English transcription.\n- `azure/fast` and `azure/realtime`; Azure models require `region`, and unsupported regions require `api_key_ref`.\n- `google/latest_long` for non-streaming multilingual transcription.\n- `distil-whisper/distil-large-v2` for lower-latency English-only non-streaming transcription.\n- `openai/whisper-large-v3-turbo` for multilingual non-streaming transcription with automatic language detection.\n- Any other `model` is the name of a community STT engine published by another organization or registered by you (its default model is used), or `<engine>/<model>` for one of that engine's own models, called with your own key (`api_key_ref`, required). See [Community STT engines](/docs/voice/stt/community-engines).",
			InnerField: "model",
		},
	},
})

var callsActionsStartConversationRelay = requestflag.WithInnerFlags(cli.Command{
	Name:        "start-conversation-relay",
	Usage:       "Start a Conversation Relay session on an active call. Conversation Relay\nconnects the call audio to your WebSocket so your application can exchange\nrealtime messages with the caller while Telnyx handles speech recognition and\ntext-to-speech. Only one AI Assistant or Conversation Relay session can be\nactive on a call at a time.",
	Description: "Start a Conversation Relay session on an active call. Conversation Relay\nconnects the call audio to your WebSocket so your application can exchange\nrealtime messages with the caller while Telnyx handles speech recognition and\ntext-to-speech. Only one AI Assistant or Conversation Relay session can be\nactive on a call at a time.\n\n**Expected Webhooks:**\n\n- `call.conversation.ended` - Sent when the Conversation Relay session ends. If\n  the customer WebSocket disconnects, the webhook payload `reason` is\n  `customer_disconnect`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "assistant",
			Usage:    "Custom parameters for the Conversation Relay session. Pass key-value data as `assistant.dynamic_variables` to make it available to the relay session.",
			BodyPath: "assistant",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to subsequent webhooks. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[bool]{
			Name:     "conversation-relay-dtmf-detection",
			Usage:    "Enable DTMF detection for the relay session.",
			Default:  false,
			BodyPath: "conversation_relay_dtmf_detection",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "conversation-relay-settings",
			Usage:    "Conversation Relay connection settings. This object can provide `url`, `dtmf_detection`, `interruptible`, `interruptible_greeting`, and `languages`. Top-level aliases override nested values when both are present.",
			BodyPath: "conversation_relay_settings",
		},
		&requestflag.Flag[string]{
			Name:     "conversation-relay-url",
			Usage:    "WebSocket URL for your Conversation Relay server. Must start with `ws://` or `wss://`.",
			BodyPath: "conversation_relay_url",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "custom-parameters",
			Usage:    "Custom key-value parameters forwarded to the relay session as `assistant.dynamic_variables`. If `assistant.dynamic_variables` is also present, these values are merged in.",
			BodyPath: "custom_parameters",
		},
		&requestflag.Flag[bool]{
			Name:     "dtmf-detection",
			Usage:    "Public alias for `conversation_relay_dtmf_detection`. If both are present, this value wins.",
			Default:  false,
			BodyPath: "dtmf_detection",
		},
		&requestflag.Flag[[]string]{
			Name:     "event",
			Usage:    "An opt-in array of outbound WebSocket message streams to subscribe to. Recognized values are `speaker-events` (sends `agentSpeaking` and `clientSpeaking` messages) and `tokens-played` (sends `tokensPlayed` messages carrying the text just played over text-to-speech). When omitted, none of these messages are sent. Unrecognized values are accepted and ignored. (The TeXML `<ConversationRelay events=\"...\">` attribute accepts the equivalent space-separated string, which is normalized to this array.)",
			BodyPath: "events",
		},
		&requestflag.Flag[string]{
			Name:     "greeting",
			Usage:    "Text played when the relay session starts.",
			BodyPath: "greeting",
		},
		&requestflag.Flag[string]{
			Name:     "interruptible",
			Usage:    "Controls when caller input can interrupt assistant speech. `any` allows speech or DTMF interruptions; `none` disables interruptions; `speech` allows speech only; `dtmf` allows DTMF only.",
			Default:  "any",
			BodyPath: "interruptible",
		},
		&requestflag.Flag[string]{
			Name:     "interruptible-greeting",
			Usage:    "Controls when caller input can interrupt assistant speech. `any` allows speech or DTMF interruptions; `none` disables interruptions; `speech` allows speech only; `dtmf` allows DTMF only.",
			Default:  "any",
			BodyPath: "interruptible_greeting",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "interruption-settings",
			Usage:    "Settings for handling caller interruptions during Conversation Relay speech.",
			BodyPath: "interruption_settings",
		},
		&requestflag.Flag[string]{
			Name:     "language",
			Usage:    "Default language for the relay session. This value is used for both text-to-speech and speech recognition.",
			Default:  "en",
			BodyPath: "language",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "language",
			Usage:    "Per-language TTS and transcription settings.",
			BodyPath: "languages",
		},
		&requestflag.Flag[string]{
			Name:     "provider",
			Usage:    "Structured voice provider. Must be supplied together with `structured_provider`.",
			BodyPath: "provider",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "structured-provider",
			Usage:    "Provider-specific structured voice settings. Must be supplied together with `provider`; Telnyx sends the value as the nested provider configuration for Conversation Relay.",
			BodyPath: "structured_provider",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "transcription",
			Usage:    "Not supported for Conversation Relay start requests. Use `transcription_engine` and `transcription_engine_config` instead.",
			BodyPath: "transcription",
		},
		&requestflag.Flag[string]{
			Name:     "transcription-engine",
			Usage:    "Engine to use for speech recognition. Legacy values `A` - `Google`, `B` - `Telnyx` are supported for backward compatibility. For Conversation Relay, use this field with `transcription_engine_config`; the `transcription` object is not supported. Any other name is the unique name of a community-registered STT engine: its key goes in `transcription_engine_config.api_key_ref` and its model, if any, in `transcription_engine_config.transcription_model` — see [Community STT engines](/docs/voice/stt/community-engines).",
			Default:  "Google",
			BodyPath: "transcription_engine",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "transcription-engine-config",
			Usage:    "Engine-specific transcription settings for Conversation Relay. This accepts the same provider-specific options used by the Call Transcription Start command, such as `transcription_model`, without requiring the engine discriminator to be repeated inside this object. With Deepgram Flux (`deepgram/flux`), `interim_results`, `eot_threshold` and `eager_eot_threshold` control the interim prompts and the `eagerEndOfTurn` and `turnResumed` frames sent to your WebSocket server.",
			BodyPath: "transcription_engine_config",
		},
		&requestflag.Flag[string]{
			Name:     "tts-provider",
			Usage:    "Text-to-speech provider. If omitted, Telnyx derives it from `voice` or `provider`.",
			BodyPath: "tts_provider",
		},
		&requestflag.Flag[string]{
			Name:     "url",
			Usage:    "Public alias for `conversation_relay_url`. Must start with `ws://` or `wss://`. If both are present, this value wins.",
			BodyPath: "url",
		},
		&requestflag.Flag[string]{
			Name:     "voice",
			Usage:    "The voice to be used by the voice assistant. Currently we support ElevenLabs, Telnyx and AWS voices.\n\n **Supported Providers:**\n- **AWS:** Use `AWS.Polly.<VoiceId>` (e.g., `AWS.Polly.Joanna`). For neural voices, which provide more realistic, human-like speech, append `-Neural` to the `VoiceId` (e.g., `AWS.Polly.Joanna-Neural`). Check the [available voices](https://docs.aws.amazon.com/polly/latest/dg/available-voices.html) for compatibility.\n- **Azure:** Use `Azure.<VoiceId>` (e.g., `Azure.en-CA-ClaraNeural`, `Azure.en-CA-LiamNeural`, `Azure.en-US-BrianMultilingualNeural`, `Azure.en-US-Ava:DragonHDLatestNeural`). For a complete list of voices, go to [Azure Voice Gallery](https://speech.microsoft.com/portal/voicegallery).\n- **ElevenLabs:** Use `ElevenLabs.<ModelId>.<VoiceId>` (e.g., `ElevenLabs.BaseModel.John`). The `ModelId` part is optional. To use ElevenLabs, you must provide your ElevenLabs API key as an integration secret under `\"voice_settings\": {\"api_key_ref\": \"<secret_id>\"}`. See [integration secrets documentation](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret) for details. Check [available voices](https://elevenlabs.io/docs/api-reference/get-voices).\n - **Telnyx:** Use `Telnyx.<model_id>.<voice_id>`\n- **Inworld:** Use `Inworld.<ModelId>.<VoiceId>` (e.g., `Inworld.Mini.Loretta`, `Inworld.Max.Oliver`, `Inworld.TTS2.Loretta`). Supported models: `Mini`, `Max`, `TTS2`.\n- **Fish Audio:** Use `FishAudio.<ModelId>.<VoiceId>` (e.g., `FishAudio.s2.1-pro.<reference_id>`). Supported models: `s3-pro`, `s2.1-pro`, `s2-pro`. `VoiceId` is a Fish Voice-Library reference ID.\n- **Soniox:** Use `Soniox.<ModelId>.<VoiceId>` (e.g., `Soniox.tts-rt-v2.Emma`). Supported model: `tts-rt-v2`. Browse the catalog via the [Voices API](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices). Every voice speaks all supported languages; set `language` to the two-letter ISO 639-1 code of the text, for example `it`. SSML is not supported. Use `voice_settings` to configure `speed` (0.7 to 1.3) and `reduce_silence`.\n- **xAI:** Use `xAI.<VoiceId>` (e.g., `xAI.eve`). Available voices: `eve`, `ara`, `rex`, `sal`, `leo`.\n- **Humain:** Use `Humain.<VoiceId>` (e.g., `Humain.sara-ar`). Available voices: `sara-en`, `abdulaziz-en`, `sara-ar`, `abdulaziz-ar`, `nourah-ar`, `abdullah-ar`. Native Arabic (Saudi dialect) and English voices only — no `ModelId` segment.",
			Default:  "Telnyx.KokoroTTS.af",
			BodyPath: "voice",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "voice-settings",
			Usage:    "The settings associated with the voice selected",
			BodyPath: "voice_settings",
		},
	},
	Action:          handleCallsActionsStartConversationRelay,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"assistant": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "assistant.dynamic-variables",
			Usage:      "Custom key-value parameters forwarded to the Conversation Relay session.",
			InnerField: "dynamic_variables",
		},
	},
	"conversation-relay-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "conversation-relay-settings.url",
			Usage:      "WebSocket URL for your Conversation Relay server. Must start with `ws://` or `wss://`.",
			InnerField: "url",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "conversation-relay-settings.dtmf-detection",
			Usage:      "Whether to enable DTMF detection during the relay session.",
			InnerField: "dtmf_detection",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "conversation-relay-settings.events",
			Usage:      "An opt-in array of outbound WebSocket message streams to subscribe to. Recognized values are `speaker-events` (sends `agentSpeaking` and `clientSpeaking` messages) and `tokens-played` (sends `tokensPlayed` messages carrying the text just played over text-to-speech). When omitted, none of these messages are sent. Unrecognized values are accepted and ignored. (The TeXML `<ConversationRelay events=\"...\">` attribute accepts the equivalent space-separated string, which is normalized to this array.)",
			InnerField: "events",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conversation-relay-settings.interruptible",
			Usage:      "Controls when caller input can interrupt assistant speech. `any` allows speech or DTMF interruptions; `none` disables interruptions; `speech` allows speech only; `dtmf` allows DTMF only.",
			InnerField: "interruptible",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conversation-relay-settings.interruptible-greeting",
			Usage:      "Controls when caller input can interrupt assistant speech. `any` allows speech or DTMF interruptions; `none` disables interruptions; `speech` allows speech only; `dtmf` allows DTMF only.",
			InnerField: "interruptible_greeting",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "conversation-relay-settings.languages",
			Usage:      "Language-specific TTS and transcription settings.",
			InnerField: "languages",
		},
	},
	"interruption-settings": {
		&requestflag.InnerFlag[bool]{
			Name:       "interruption-settings.enable",
			Usage:      "Legacy boolean form. `true` is equivalent to `interruptible=any`; `false` is equivalent to `interruptible=none`.",
			InnerField: "enable",
		},
		&requestflag.InnerFlag[string]{
			Name:       "interruption-settings.interruptible",
			Usage:      "Controls when caller input can interrupt assistant speech. `any` allows speech or DTMF interruptions; `none` disables interruptions; `speech` allows speech only; `dtmf` allows DTMF only.",
			InnerField: "interruptible",
		},
		&requestflag.InnerFlag[string]{
			Name:       "interruption-settings.interruptible-greeting",
			Usage:      "Controls when caller input can interrupt assistant speech. `any` allows speech or DTMF interruptions; `none` disables interruptions; `speech` allows speech only; `dtmf` allows DTMF only.",
			InnerField: "interruptible_greeting",
		},
		&requestflag.InnerFlag[string]{
			Name:       "interruption-settings.welcome-greeting-interruptible",
			Usage:      "Controls when caller input can interrupt assistant speech. `any` allows speech or DTMF interruptions; `none` disables interruptions; `speech` allows speech only; `dtmf` allows DTMF only.",
			InnerField: "welcome_greeting_interruptible",
		},
	},
	"language": {
		&requestflag.InnerFlag[string]{
			Name:       "language.language",
			Usage:      "BCP 47 language tag for this language configuration.",
			InnerField: "language",
		},
		&requestflag.InnerFlag[string]{
			Name:       "language.speech-model",
			Usage:      "Conversation Relay speech model. Prefer `transcription_engine_config.transcription_model` when configuring speech-to-text.",
			InnerField: "speech_model",
		},
		&requestflag.InnerFlag[string]{
			Name:       "language.transcription-engine",
			Usage:      "Engine to use for speech recognition. Legacy values `A` - `Google`, `B` - `Telnyx` are supported for backward compatibility. When provided in a Conversation Relay language entry, Telnyx derives `transcription_provider` and `speech_model` for that language. Any other name is the unique name of a community-registered STT engine: its key goes in `transcription_engine_config.api_key_ref` and its model, if any, in `transcription_engine_config.transcription_model` — see [Community STT engines](/docs/voice/stt/community-engines).",
			InnerField: "transcription_engine",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "language.transcription-engine-config",
			Usage:      "Engine-specific transcription settings for Conversation Relay. This accepts the same provider-specific options used by the Call Transcription Start command, such as `transcription_model`, without requiring the engine discriminator to be repeated inside this object. With Deepgram Flux (`deepgram/flux`), `interim_results`, `eot_threshold` and `eager_eot_threshold` control the interim prompts and the `eagerEndOfTurn` and `turnResumed` frames sent to your WebSocket server.",
			InnerField: "transcription_engine_config",
		},
		&requestflag.InnerFlag[string]{
			Name:       "language.transcription-provider",
			Usage:      "Conversation Relay transcription provider name. Prefer `transcription_engine` when configuring speech-to-text.",
			InnerField: "transcription_provider",
		},
		&requestflag.InnerFlag[string]{
			Name:       "language.tts-provider",
			Usage:      "Text-to-speech provider for this language. If omitted and `voice` is provided, Telnyx derives the provider from the voice identifier.",
			InnerField: "tts_provider",
		},
		&requestflag.InnerFlag[string]{
			Name:       "language.voice",
			Usage:      "Voice identifier for this language.",
			InnerField: "voice",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "language.voice-settings",
			Usage:      "The settings associated with the voice selected",
			InnerField: "voice_settings",
		},
	},
	"transcription-engine-config": {
		&requestflag.InnerFlag[float64]{
			Name:       "transcription-engine-config.eager-eot-threshold",
			Usage:      "Deepgram Flux: confidence at which an `eagerEndOfTurn` frame is sent before the final prompt, followed by `turnResumed` if the caller keeps talking. When omitted, these frames are not sent.",
			InnerField: "eager_eot_threshold",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "transcription-engine-config.eot-threshold",
			Usage:      "Deepgram Flux: confidence required to end the caller's turn.",
			InnerField: "eot_threshold",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "transcription-engine-config.interim-results",
			Usage:      "Deepgram Flux: send interim transcripts as `prompt` frames with `last: false`.",
			InnerField: "interim_results",
		},
	},
})

var callsActionsStartForking = cli.Command{
	Name:        "start-forking",
	Usage:       "Call forking allows you to stream the media from a call to a specific target in\nrealtime. This stream can be used to enable realtime audio analysis to support a\nvariety of use cases, including fraud detection, or the creation of AI-generated\naudio responses. Requests must specify either the `target` attribute or the `rx`\nand `tx` attributes.",
	Description: "Call forking allows you to stream the media from a call to a specific target in\nrealtime. This stream can be used to enable realtime audio analysis to support a\nvariety of use cases, including fraud detection, or the creation of AI-generated\naudio responses. Requests must specify either the `target` attribute or the `rx`\nand `tx` attributes.\n\n**Expected Webhooks:**\n\n- `call.fork.started`\n- `call.fork.stopped`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "rx",
			Usage:    "The network target, <udp:ip_address:port>, where the call's incoming RTP media packets should be forwarded.",
			BodyPath: "rx",
		},
		&requestflag.Flag[string]{
			Name:     "stream-type",
			Usage:    "Optionally specify a media type to stream. If `decrypted` selected, Telnyx will decrypt incoming SIP media before forking to the target. `rx` and `tx` are required fields if `decrypted` selected.",
			Default:  "decrypted",
			BodyPath: "stream_type",
		},
		&requestflag.Flag[string]{
			Name:     "tx",
			Usage:    "The network target, <udp:ip_address:port>, where the call's outgoing RTP media packets should be forwarded.",
			BodyPath: "tx",
		},
	},
	Action:          handleCallsActionsStartForking,
	HideHelpCommand: true,
}

var callsActionsStartNoiseSuppression = requestflag.WithInnerFlags(cli.Command{
	Name:        "start-noise-suppression",
	Usage:       "Start noise suppression on an active call to reduce background noise.",
	Description: "Start noise suppression on an active call to reduce background noise.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "direction",
			Usage:    "The direction of the audio stream to be noise suppressed.",
			Default:  "inbound",
			BodyPath: "direction",
		},
		&requestflag.Flag[string]{
			Name:     "noise-suppression-engine",
			Usage:    "The engine to use for noise suppression.\nFor backward compatibility, engines A, B, C, and D are also supported, but are deprecated:\n A - Denoiser\n B - DeepFilterNet\n C - Krisp\n D - AiCoustics",
			Default:  "Denoiser",
			BodyPath: "noise_suppression_engine",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "noise-suppression-engine-config",
			Usage:    "Configuration parameters for noise suppression engines. Different engines support different parameters.",
			BodyPath: "noise_suppression_engine_config",
		},
	},
	Action:          handleCallsActionsStartNoiseSuppression,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"noise-suppression-engine-config": {
		&requestflag.InnerFlag[int64]{
			Name:       "noise-suppression-engine-config.attenuation-limit",
			Usage:      "The attenuation limit for noise suppression (0-100). Only applicable for DeepFilterNet.",
			InnerField: "attenuation_limit",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "noise-suppression-engine-config.enhancement-level",
			Usage:      "Enhancement intensity (0.0-1.0). Only applicable for AiCoustics.",
			InnerField: "enhancement_level",
		},
		&requestflag.InnerFlag[string]{
			Name:       "noise-suppression-engine-config.family",
			Usage:      "AiCoustics model family. 'sparrow' optimized for human-to-human calls, 'quail' optimized for Voice AI/STT. Only applicable for AiCoustics.",
			InnerField: "family",
		},
		&requestflag.InnerFlag[string]{
			Name:       "noise-suppression-engine-config.mode",
			Usage:      "Processing mode. Only applicable for DeepFilterNet.",
			InnerField: "mode",
		},
		&requestflag.InnerFlag[string]{
			Name:       "noise-suppression-engine-config.model",
			Usage:      "The Krisp model to use. Only applicable for Krisp.",
			InnerField: "model",
		},
		&requestflag.InnerFlag[string]{
			Name:       "noise-suppression-engine-config.size",
			Usage:      "AiCoustics model size. 's' and 'l' work with both families. 'xs' and 'xxs' are sparrow-only. 'vf_l' and 'vf_1_1_l' are quail-only. Only applicable for AiCoustics.",
			InnerField: "size",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "noise-suppression-engine-config.suppression-level",
			Usage:      "Suppression level (0.0-100.0). Only applicable for Krisp.",
			InnerField: "suppression_level",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "noise-suppression-engine-config.voice-gain",
			Usage:      "Voice gain multiplier (0.1-4.0). Only applicable for AiCoustics.",
			InnerField: "voice_gain",
		},
	},
})

var callsActionsStartPlayback = cli.Command{
	Name:        "start-playback",
	Usage:       "Play an audio file on the call. If multiple play audio commands are issued\nconsecutively, the audio files will be placed in a queue awaiting playback.",
	Description: "Play an audio file on the call. If multiple play audio commands are issued\nconsecutively, the audio files will be placed in a queue awaiting playback.\n\n_Notes:_\n\n- When `overlay` is enabled, `target_legs` is limited to `self`.\n- A customer cannot Play Audio with `overlay=true` unless there is a Play Audio\n  with `overlay=false` actively playing.\n\n**Expected Webhooks:**\n\n- `call.playback.started`\n- `call.playback.ended`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "audio-type",
			Usage:    "Specifies the type of audio provided in `audio_url` or `playback_content`.",
			Default:  "mp3",
			BodyPath: "audio_type",
		},
		&requestflag.Flag[string]{
			Name:     "audio-url",
			Usage:    "The URL of a file to be played back on the call. The URL can point to either a WAV or MP3 file. media_name and audio_url cannot be used together in one request.",
			BodyPath: "audio_url",
		},
		&requestflag.Flag[bool]{
			Name:     "cache-audio",
			Usage:    "Caches the audio file. Useful when playing the same audio file multiple times during the call.",
			Default:  true,
			BodyPath: "cache_audio",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[any]{
			Name:     "loop",
			BodyPath: "loop",
		},
		&requestflag.Flag[string]{
			Name:     "media-name",
			Usage:    "The media_name of a file to be played back on the call. The media_name must point to a file previously uploaded to api.telnyx.com/v2/media by the same user/organization. The file must either be a WAV or MP3 file.",
			BodyPath: "media_name",
		},
		&requestflag.Flag[bool]{
			Name:     "overlay",
			Usage:    "When enabled, audio will be mixed on top of any other audio that is actively being played back. Note that `overlay: true` will only work if there is another audio file already being played on the call.",
			Default:  false,
			BodyPath: "overlay",
		},
		&requestflag.Flag[string]{
			Name:     "playback-content",
			Usage:    "Allows a user to provide base64 encoded mp3 or wav. Note: when using this parameter, `media_url` and `media_name` in the `playback_started` and `playback_ended` webhooks will be empty",
			BodyPath: "playback_content",
		},
		&requestflag.Flag[string]{
			Name:     "stop",
			Usage:    "When specified, it stops the current audio being played. Specify `current` to stop the current audio being played, and to play the next file in the queue. Specify `all` to stop the current audio file being played and to also clear all audio files from the queue.",
			BodyPath: "stop",
		},
		&requestflag.Flag[string]{
			Name:     "target-legs",
			Usage:    "Specifies the leg or legs on which audio will be played. If supplied, the value must be either `self`, `opposite` or `both`.",
			Default:  "self",
			BodyPath: "target_legs",
		},
	},
	Action:          handleCallsActionsStartPlayback,
	HideHelpCommand: true,
}

var callsActionsStartRecording = cli.Command{
	Name:        "start-recording",
	Usage:       "Start recording the call. Recording will stop on call hang-up, or can be\ninitiated via the Stop Recording command.",
	Description: "Start recording the call. Recording will stop on call hang-up, or can be\ninitiated via the Stop Recording command.\n\n**Expected Webhooks:**\n\n- `call.recording.saved`\n- `call.recording.transcription.saved`\n- `call.recording.error`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "channels",
			Usage:    "When `dual`, final audio file will be stereo recorded with the first leg on channel A, and the rest on channel B.",
			Required: true,
			BodyPath: "channels",
		},
		&requestflag.Flag[string]{
			Name:     "format",
			Usage:    "The audio file format used when storing the call recording. Can be either `mp3` or `wav`.",
			Required: true,
			BodyPath: "format",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "custom-file-name",
			Usage:    "The custom recording file name to be used instead of the default `call_leg_id`. Telnyx will still add a Unix timestamp suffix.",
			BodyPath: "custom_file_name",
		},
		&requestflag.Flag[int64]{
			Name:     "max-length",
			Usage:    "Defines the maximum length for the recording in seconds. The minimum value is 0. The maximum value is 43,200. The default value is 0 (infinite)",
			Default:  0,
			BodyPath: "max_length",
		},
		&requestflag.Flag[bool]{
			Name:     "play-beep",
			Usage:    "If enabled, a beep sound will be played at the start of a recording.",
			BodyPath: "play_beep",
		},
		&requestflag.Flag[string]{
			Name:     "recording-track",
			Usage:    "The audio track to be recorded. Can be either `both`, `inbound` or `outbound`. If only single track is specified (`inbound`, `outbound`), `channels` configuration is ignored and it will be recorded as mono (single channel).",
			Default:  "both",
			BodyPath: "recording_track",
		},
		&requestflag.Flag[[]string]{
			Name:     "redaction",
			Usage:    "Silences spoken details of the given kinds in the recording: `pci` (card number, expiry date, security code), `pii` (personal details such as names, phone numbers, addresses and other identifying numbers) and `phi` (health details such as medications, doses and conditions). Redaction works on English speech only. Redacted recordings are charged at the Deepgram speech-to-text rate.\n\nNote: when redaction is enabled, transcription is forced on and requires a Deepgram transcription engine with an English transcription language.",
			BodyPath: "redaction",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-secs",
			Usage:    "The number of seconds that Telnyx will wait for the recording to be stopped if silence is detected. The timer only starts when the speech is detected. Please note that call transcription is used to detect silence and the related charge will be applied. The minimum value is 0. The default value is 0 (infinite)",
			Default:  0,
			BodyPath: "timeout_secs",
		},
		&requestflag.Flag[bool]{
			Name:     "transcription",
			Usage:    "Enable post recording transcription. The default value is false.",
			Default:  false,
			BodyPath: "transcription",
		},
		&requestflag.Flag[string]{
			Name:     "transcription-engine",
			Usage:    "Engine to use for speech recognition. `A` - `Google`, `B` - `Telnyx`, `deepgram/nova-3` - `Deepgram Nova-3`, `nvidia/parakeet-v3` - `NVIDIA Parakeet`. Note: `deepgram/nova-3` supports only `en` and `en-{Region}` languages. When `redaction` is set, leave this out or set a Deepgram engine.",
			Default:  "A",
			BodyPath: "transcription_engine",
		},
		&requestflag.Flag[string]{
			Name:     "transcription-language",
			Usage:    "Language code for transcription. Note: Not all languages are supported by all transcription engines (google, telnyx, deepgram). See engine-specific documentation for supported values.",
			Default:  "en-US",
			BodyPath: "transcription_language",
		},
		&requestflag.Flag[int64]{
			Name:     "transcription-max-speaker-count",
			Usage:    "Defines maximum number of speakers in the conversation. Applies to `google` and `nvidia/parakeet-v3` engines only. With `nvidia/parakeet-v3`, it must be from 1 to 8.",
			Default:  6,
			BodyPath: "transcription_max_speaker_count",
		},
		&requestflag.Flag[int64]{
			Name:     "transcription-min-speaker-count",
			Usage:    "Defines minimum number of speakers in the conversation. Applies to `google` engine only.",
			Default:  2,
			BodyPath: "transcription_min_speaker_count",
		},
		&requestflag.Flag[bool]{
			Name:     "transcription-profanity-filter",
			Usage:    "Enables profanity_filter. Applies to `google` engine only.",
			Default:  false,
			BodyPath: "transcription_profanity_filter",
		},
		&requestflag.Flag[bool]{
			Name:     "transcription-speaker-diarization",
			Usage:    "Enables speaker diarization. Applies to `google` and `nvidia/parakeet-v3` engines only.",
			Default:  false,
			BodyPath: "transcription_speaker_diarization",
		},
		&requestflag.Flag[string]{
			Name:     "trim",
			Usage:    "When set to `trim-silence`, silence will be removed from the beginning and end of the recording.",
			BodyPath: "trim",
		},
	},
	Action:          handleCallsActionsStartRecording,
	HideHelpCommand: true,
}

var callsActionsStartSiprec = cli.Command{
	Name:        "start-siprec",
	Usage:       "Start siprec session to configured in SIPREC connector SRS.",
	Description: "Start siprec session to configured in SIPREC connector SRS.\n\n**Expected Webhooks:**\n\n- `siprec.started`\n- `siprec.stopped`\n- `siprec.failed`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "connector-name",
			Usage:    "Name of configured SIPREC connector to be used.",
			BodyPath: "connector_name",
		},
		&requestflag.Flag[bool]{
			Name:     "include-metadata-custom-headers",
			Usage:    "When set, custom parameters will be added as metadata (recording.session.ExtensionParameters). Otherwise, they’ll be added to sip headers.",
			BodyPath: "include_metadata_custom_headers",
		},
		&requestflag.Flag[bool]{
			Name:     "secure",
			Usage:    "Controls whether to encrypt media sent to your SRS using SRTP and TLS. When set you need to configure SRS port in your connector to 5061.",
			BodyPath: "secure",
		},
		&requestflag.Flag[int64]{
			Name:     "session-timeout-secs",
			Usage:    "Sets `Session-Expires` header to the INVITE. A reinvite is sent every half the value set. Usefull for session keep alive. Minimum value is 90, set to 0 to disable.",
			Default:  1800,
			BodyPath: "session_timeout_secs",
		},
		&requestflag.Flag[string]{
			Name:     "sip-transport",
			Usage:    "Specifies SIP transport protocol.",
			Default:  "udp",
			BodyPath: "sip_transport",
		},
		&requestflag.Flag[string]{
			Name:     "siprec-track",
			Usage:    "Specifies which track should be sent on siprec session.",
			Default:  "both_tracks",
			BodyPath: "siprec_track",
		},
	},
	Action:          handleCallsActionsStartSiprec,
	HideHelpCommand: true,
}

var callsActionsStartStreaming = requestflag.WithInnerFlags(cli.Command{
	Name:        "start-streaming",
	Usage:       "Start streaming the media from a call to a specific WebSocket address or\nDialogflow connection in near-realtime. Audio will be delivered as\nbase64-encoded RTP payload (raw audio), wrapped in JSON payloads.",
	Description: "Start streaming the media from a call to a specific WebSocket address or\nDialogflow connection in near-realtime. Audio will be delivered as\nbase64-encoded RTP payload (raw audio), wrapped in JSON payloads.\n\nPlease find more details about media streaming messages specification under the\n[link](https://developers.telnyx.com/docs/voice/programmable-voice/media-streaming).\n\n**Expected Webhooks:**\n\n- `streaming.started`\n- `streaming.stopped`\n- `streaming.failed`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "custom-parameter",
			Usage:    "Custom parameters to be sent as part of the WebSocket connection.",
			BodyPath: "custom_parameters",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "dialogflow-config",
			BodyPath: "dialogflow_config",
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
			Name:     "stream-auth-token",
			Usage:    "An authentication token to be sent as part of the WebSocket connection. Maximum length is 4000 characters.",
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
	},
	Action:          handleCallsActionsStartStreaming,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"custom-parameter": {
		&requestflag.InnerFlag[string]{
			Name:       "custom-parameter.name",
			Usage:      "The name of the custom parameter.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "custom-parameter.value",
			Usage:      "The value of the custom parameter.",
			InnerField: "value",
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
})

var callsActionsStartTranscription = cli.Command{
	Name:        "start-transcription",
	Usage:       "Start real-time transcription. Transcription will stop on call hang-up, or can\nbe initiated via the Transcription stop command.",
	Description: "Start real-time transcription. Transcription will stop on call hang-up, or can\nbe initiated via the Transcription stop command.\n\n**Expected Webhooks:**\n\n- `call.transcription`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "transcription-engine",
			Usage:    "Engine to use for speech recognition. Legacy values `A` - `Google`, `B` - `Telnyx` are supported for backward compatibility. Any other name is the unique name of a community-registered STT engine, called with the key in `transcription_engine_config.api_key_ref` — see [Community STT engines](/docs/voice/stt/community-engines).",
			Default:  "Google",
			BodyPath: "transcription_engine",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "transcription-engine-config",
			Usage:    "Engine-specific settings. For a built-in engine, the object matching `transcription_engine`. For a community engine, its settings: the required `api_key_ref`, and an optional `transcription_model`, `language` and `interim_results`.",
			BodyPath: "transcription_engine_config",
		},
		&requestflag.Flag[string]{
			Name:     "transcription-tracks",
			Usage:    "Indicates which leg of the call will be transcribed. Use `inbound` for the leg that requested the transcription, `outbound` for the other leg, and `both` for both legs of the call. Will default to `inbound`.",
			Default:  "inbound",
			BodyPath: "transcription_tracks",
		},
	},
	Action:          handleCallsActionsStartTranscription,
	HideHelpCommand: true,
}

var callsActionsStopAIAssistant = cli.Command{
	Name:        "stop-ai-assistant",
	Usage:       "Stops the AI assistant currently engaged on the call. The call remains active\nand can continue with other call control commands.",
	Description: "Stops the AI assistant currently engaged on the call. The call remains active\nand can continue with other call control commands.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
	},
	Action:          handleCallsActionsStopAIAssistant,
	HideHelpCommand: true,
}

var callsActionsStopConversationRelay = cli.Command{
	Name:        "stop-conversation-relay",
	Usage:       "Stop the active Conversation Relay session on a call.",
	Description: "Stop the active Conversation Relay session on a call.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to subsequent webhooks. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
	},
	Action:          handleCallsActionsStopConversationRelay,
	HideHelpCommand: true,
}

var callsActionsStopForking = cli.Command{
	Name:        "stop-forking",
	Usage:       "Stop forking a call.",
	Description: "Stop forking a call.\n\n**Expected Webhooks:**\n\n- `call.fork.stopped`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "stream-type",
			Usage:    "Optionally specify a `stream_type`. This should match the `stream_type` that was used in `fork_start` command to properly stop the fork.",
			Default:  "raw",
			BodyPath: "stream_type",
		},
	},
	Action:          handleCallsActionsStopForking,
	HideHelpCommand: true,
}

var callsActionsStopGather = cli.Command{
	Name:        "stop-gather",
	Usage:       "Stop current gather.",
	Description: "Stop current gather.\n\n**Expected Webhooks:**\n\n- `call.gather.ended`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
	},
	Action:          handleCallsActionsStopGather,
	HideHelpCommand: true,
}

var callsActionsStopNoiseSuppression = cli.Command{
	Name:        "stop-noise-suppression",
	Usage:       "Stop noise suppression previously started on an active call.",
	Description: "Stop noise suppression previously started on an active call.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
	},
	Action:          handleCallsActionsStopNoiseSuppression,
	HideHelpCommand: true,
}

var callsActionsStopPlayback = cli.Command{
	Name:        "stop-playback",
	Usage:       "Stop audio being played on the call.",
	Description: "Stop audio being played on the call.\n\n**Expected Webhooks:**\n\n- `call.playback.ended` or `call.speak.ended`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[bool]{
			Name:     "overlay",
			Usage:    "When enabled, it stops the audio being played in the overlay queue.",
			Default:  false,
			BodyPath: "overlay",
		},
		&requestflag.Flag[string]{
			Name:     "stop",
			Usage:    "Use `current` to stop the current audio being played. Use `all` to stop the current audio file being played and clear all audio files from the queue.",
			Default:  "all",
			BodyPath: "stop",
		},
	},
	Action:          handleCallsActionsStopPlayback,
	HideHelpCommand: true,
}

var callsActionsStopRecording = cli.Command{
	Name:        "stop-recording",
	Usage:       "Stop recording the call.",
	Description: "Stop recording the call.\n\n**Expected Webhooks:**\n\n- `call.recording.saved`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "recording-id",
			Usage:    "Uniquely identifies the resource.",
			BodyPath: "recording_id",
		},
	},
	Action:          handleCallsActionsStopRecording,
	HideHelpCommand: true,
}

var callsActionsStopSiprec = cli.Command{
	Name:        "stop-siprec",
	Usage:       "Stop SIPREC session.",
	Description: "Stop SIPREC session.\n\n**Expected Webhooks:**\n\n- `siprec.stopped`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
	},
	Action:          handleCallsActionsStopSiprec,
	HideHelpCommand: true,
}

var callsActionsStopStreaming = cli.Command{
	Name:        "stop-streaming",
	Usage:       "Stop streaming a call to a WebSocket.",
	Description: "Stop streaming a call to a WebSocket.\n\n**Expected Webhooks:**\n\n- `streaming.stopped`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "stream-id",
			Usage:    "Identifies the stream. If the `stream_id` is not provided the command stops all streams associated with a given `call_control_id`.",
			BodyPath: "stream_id",
		},
	},
	Action:          handleCallsActionsStopStreaming,
	HideHelpCommand: true,
}

var callsActionsStopTranscription = cli.Command{
	Name:        "stop-transcription",
	Usage:       "Stops real-time transcription on the call. Transcription webhooks cease once the\ncommand takes effect; the call itself is unaffected.",
	Description: "Stops real-time transcription on the call. Transcription webhooks cease once the\ncommand takes effect; the call itself is unaffected.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
	},
	Action:          handleCallsActionsStopTranscription,
	HideHelpCommand: true,
}

var callsActionsSwitchSupervisorRole = cli.Command{
	Name:        "switch-supervisor-role",
	Usage:       "Switch the supervisor role for a bridged call. This allows switching between\ndifferent supervisor modes during an active call",
	Description: "Switch the supervisor role for a bridged call. This allows switching between\ndifferent supervisor modes during an active call",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "role",
			Usage:    "The supervisor role to switch to. 'barge' allows speaking to both parties, 'whisper' allows speaking to caller only, 'monitor' allows listening only.",
			Required: true,
			BodyPath: "role",
		},
	},
	Action:          handleCallsActionsSwitchSupervisorRole,
	HideHelpCommand: true,
}

var callsActionsTransfer = requestflag.WithInnerFlags(cli.Command{
	Name:        "transfer",
	Usage:       "Transfer a call to a new destination. If the transfer is unsuccessful, a\n`call.hangup` webhook for the other call (Leg B) will be sent indicating that\nthe transfer could not be completed. The original call will remain active and\nmay be issued additional commands, potentially transfering the call to an\nalternate destination.",
	Description: "Transfer a call to a new destination. If the transfer is unsuccessful, a\n`call.hangup` webhook for the other call (Leg B) will be sent indicating that\nthe transfer could not be completed. The original call will remain active and\nmay be issued additional commands, potentially transfering the call to an\nalternate destination.\n\n**Expected Webhooks:**\n\n- `call.initiated`\n- `call.bridged` to Leg B\n- `call.answered` or `call.hangup`\n- `call.machine.detection.ended` if `answering_machine_detection` was requested\n- `call.machine.greeting.ended` if `answering_machine_detection` was requested\n  to detect the end of machine greeting\n- `call.machine.premium.detection.ended` if\n  `answering_machine_detection=premium` was requested\n- `call.machine.premium.greeting.ended` if `answering_machine_detection=premium`\n  was requested and a beep was detected\n- `call.machine.premium.call_screening.detected` if\n  `answering_machine_detection=premium_ios_call_screening_detection` was\n  requested and an Apple Call Screening tone was detected",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "to",
			Usage:    "The DID or SIP URI to dial out to. For SIP URI destinations, append `;secure=true` or `;secure=srtp` to enable SRTP media encryption for that endpoint, or `;secure=dtls` to enable DTLS media encryption for that endpoint. If `media_encryption` is set to `SRTP` or `DTLS`, it takes precedence over any per-endpoint `secure` URI parameter. You may also append a comma followed by DTMF digits (e.g. `+18004247767,200`) to play those digits as DTMF once the transfer destination answers — equivalent to setting `send_digits_on_answer` separately. If both are present, the explicit `send_digits_on_answer` parameter takes precedence.",
			Required: true,
			BodyPath: "to",
		},
		&requestflag.Flag[string]{
			Name:     "answering-machine-detection",
			Usage:    "Enables Answering Machine Detection. When a call is answered, Telnyx runs real-time detection to determine if it was picked up by a human or a machine and sends an `call.machine.detection.ended` webhook with the analysis result. If 'greeting_end' or 'detect_words' is used and a 'machine' is detected, you will receive another 'call.machine.greeting.ended' webhook when the answering machine greeting ends with a beep or silence. If `detect_beep` is used, you will only receive 'call.machine.greeting.ended' if a beep is detected. If `answering_machine_detection` is set to `premium_ios_call_screening_detection`, Premium AMD runs with iOS Call Screening support: after an initial `machine` result, Telnyx listens for the iOS call-screening prompt to end or for an Apple Call Screening tone, sends `call.machine.premium.greeting.ended` with `result=prompt_ended` or `call.machine.premium.call_screening.detected` with `result=screening` respectively. When the Apple Call Screening tone is detected, Premium AMD is restarted on the screened call and a `call.machine.premium.detection.ended` webhook with the post-screening classification follows.",
			Default:  "disabled",
			BodyPath: "answering_machine_detection",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "answering-machine-detection-config",
			Usage:    "Optional configuration parameters to modify 'answering_machine_detection' performance. Only `total_analysis_time_millis` and `greeting_duration_millis` parameters are applicable when `premium` is selected as answering_machine_detection. `prompt_end_timeout_millis` is additionally applicable when `premium_ios_call_screening_detection` is selected.",
			BodyPath: "answering_machine_detection_config",
		},
		&requestflag.Flag[string]{
			Name:     "audio-url",
			Usage:    "The URL of a file to be played back when the transfer destination answers before bridging the call. The URL can point to either a WAV or MP3 file. media_name and audio_url cannot be used together in one request.",
			BodyPath: "audio_url",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "custom-header",
			Usage:    "Custom headers to be added to the SIP INVITE.",
			BodyPath: "custom_headers",
		},
		&requestflag.Flag[string]{
			Name:     "diversion",
			Usage:    "The `to` number of an active inbound call, in +E164 format. Telnyx checks whether there is currently an active inbound call where `to` matches this `diversion` value and `from` matches the `from` number supplied for this request. If such a call exists, the `from` number is treated as verified (since it is already on an active inbound call to you) and can be used as the caller id for this outbound call.",
			BodyPath: "diversion",
		},
		&requestflag.Flag[bool]{
			Name:     "early-media",
			Usage:    "If set to false, early media will not be passed to the originating leg.",
			Default:  true,
			BodyPath: "early_media",
		},
		&requestflag.Flag[string]{
			Name:     "from",
			Usage:    "The `from` number to be used as the caller id presented to the destination (`to` number). The number should be in +E164 format. This attribute will default to the `to` number of the original call if omitted.",
			BodyPath: "from",
		},
		&requestflag.Flag[string]{
			Name:     "from-display-name",
			Usage:    "The `from_display_name` string to be used as the caller id name (SIP From Display Name) presented to the destination (`to` number). The string should have a maximum of 128 characters, containing only letters, numbers, spaces, and -_~!.+ special characters. If ommited, the display name will be the same as the number in the `from` field.",
			BodyPath: "from_display_name",
		},
		&requestflag.Flag[string]{
			Name:     "media-encryption",
			Usage:    "Defines whether media should be encrypted on the new call leg. For SIP URI destinations, media encryption can also be requested per endpoint with the `secure` URI parameter: `;secure=true` or `;secure=srtp` enables SRTP, and `;secure=dtls` enables DTLS. This parameter, when set to `SRTP` or `DTLS`, takes precedence over the per-endpoint `secure` value.",
			Default:  "disabled",
			BodyPath: "media_encryption",
		},
		&requestflag.Flag[string]{
			Name:     "media-name",
			Usage:    "The media_name of a file to be played back when the transfer destination answers before bridging the call. The media_name must point to a file previously uploaded to api.telnyx.com/v2/media by the same user/organization. The file must either be a WAV or MP3 file.",
			BodyPath: "media_name",
		},
		&requestflag.Flag[string]{
			Name:     "mute-dtmf",
			Usage:    "When enabled, DTMF tones are not passed to the call participant. The webhooks containing the DTMF information will be sent.",
			Default:  "none",
			BodyPath: "mute_dtmf",
		},
		&requestflag.Flag[string]{
			Name:     "park-after-unbridge",
			Usage:    "Specifies behavior after the bridge ends (i.e. the opposite leg either hangs up or is transferred). If supplied with the value `self`, the current leg will be parked after unbridge. If not set, the default behavior is to hang up the leg.",
			BodyPath: "park_after_unbridge",
		},
		&requestflag.Flag[string]{
			Name:     "preferred-codecs",
			Usage:    "The list of comma-separated codecs in order of preference to be used during the call. The codecs supported are `G722`, `PCMU`, `PCMA`, `G729`, `OPUS`, `VP8`, `H264`, `AMR-WB`.",
			BodyPath: "preferred_codecs",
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
		&requestflag.Flag[string]{
			Name:     "send-digits-on-answer",
			Usage:    "DTMF digits to send automatically after the transfer destination answers. Useful for reaching an extension behind an IVR (e.g. `\"200\"` to dial extension 200 once the called party picks up). Allowed characters: `0-9`, `A-D`, `w` (0.5s pause), `W` (1s pause), `*`, `#`. Maximum 64 characters. When omitted, no automatic DTMF is sent. May also be supplied inline by appending `,<digits>` to `to` (e.g. `to=+18004247767,200`); if both forms are present, this explicit field takes precedence.",
			BodyPath: "send_digits_on_answer",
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
			Usage:    "SIP headers to be added to the SIP INVITE. Currently only User-to-User header is supported.",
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
			Name:     "target-leg-client-state",
			Usage:    "Use this field to add state to every subsequent webhook for the new leg. It must be a valid Base-64 encoded string.",
			BodyPath: "target_leg_client_state",
		},
		&requestflag.Flag[int64]{
			Name:     "time-limit-secs",
			Usage:    "Sets the maximum duration of a Call Control Leg in seconds. If the time limit is reached, the call will hangup and a `call.hangup` webhook with a `hangup_cause` of `time_limit` will be sent. For example, by setting a time limit of 120 seconds, a Call Leg will be automatically terminated two minutes after being answered. The default time limit is 14,400 seconds (4 hours). The maximum allowed call length is 43,200 seconds (12 hours).",
			Default:  14400,
			BodyPath: "time_limit_secs",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-secs",
			Usage:    "The number of seconds that Telnyx will wait for the call to be answered by the destination to which it is being transferred. If the timeout is reached before an answer is received, the call will hangup and a `call.hangup` webhook with a `hangup_cause` of `timeout` will be sent. Minimum value is 5 seconds. Maximum value is 600 seconds.",
			Default:  30,
			BodyPath: "timeout_secs",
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
			Usage:    "A map of event types to arrays of webhook URLs. When an event of the specified type occurs, the webhook URLs associated with that event type will be called instead of `webhook_url`. Events not mapped here will use the default `webhook_url`.",
			BodyPath: "webhook_urls",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-urls-method",
			Usage:    "HTTP request method to invoke `webhook_urls`.",
			Default:  "POST",
			BodyPath: "webhook_urls_method",
		},
	},
	Action:          handleCallsActionsTransfer,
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
})

var callsActionsUpdateClientState = cli.Command{
	Name:        "update-client-state",
	Usage:       "Updates the client state associated with the call. Client state is an opaque\nvalue echoed back in subsequent webhooks for the call, letting you correlate\nevents with your application's state.",
	Description: "Updates the client state associated with the call. Client state is an opaque\nvalue echoed back in subsequent webhooks for the call, letting you correlate\nevents with your application's state.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Required:  true,
			PathParam: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			Required: true,
			BodyPath: "client_state",
		},
	},
	Action:          handleCallsActionsUpdateClientState,
	HideHelpCommand: true,
}

func handleCallsActionsAddAIAssistantMessages(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionAddAIAssistantMessagesParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.AddAIAssistantMessages(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions add-ai-assistant-messages",
		Transform:      transform,
	})
}

func handleCallsActionsAnswer(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionAnswerParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.Answer(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions answer",
		Transform:      transform,
	})
}

func handleCallsActionsBridge(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("call-control-id-to-bridge") && len(unusedArgs) > 0 {
		cmd.Set("call-control-id-to-bridge", unusedArgs[0])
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

	params := telnyx.CallActionBridgeParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.Bridge(
		ctx,
		cmd.Value("call-control-id-to-bridge").(string),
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
		Title:          "calls:actions bridge",
		Transform:      transform,
	})
}

func handleCallsActionsEnqueue(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionEnqueueParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.Enqueue(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions enqueue",
		Transform:      transform,
	})
}

func handleCallsActionsGather(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionGatherParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.Gather(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions gather",
		Transform:      transform,
	})
}

func handleCallsActionsGatherUsingAI(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionGatherUsingAIParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.GatherUsingAI(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions gather-using-ai",
		Transform:      transform,
	})
}

func handleCallsActionsGatherUsingAudio(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionGatherUsingAudioParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.GatherUsingAudio(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions gather-using-audio",
		Transform:      transform,
	})
}

func handleCallsActionsGatherUsingSpeak(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionGatherUsingSpeakParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.GatherUsingSpeak(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions gather-using-speak",
		Transform:      transform,
	})
}

func handleCallsActionsHangup(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionHangupParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.Hangup(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions hangup",
		Transform:      transform,
	})
}

func handleCallsActionsJoinAIAssistant(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionJoinAIAssistantParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.JoinAIAssistant(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions join-ai-assistant",
		Transform:      transform,
	})
}

func handleCallsActionsLeaveQueue(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionLeaveQueueParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.LeaveQueue(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions leave-queue",
		Transform:      transform,
	})
}

func handleCallsActionsPauseRecording(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionPauseRecordingParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.PauseRecording(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions pause-recording",
		Transform:      transform,
	})
}

func handleCallsActionsPay(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionPayParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.Pay(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions pay",
		Transform:      transform,
	})
}

func handleCallsActionsRefer(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionReferParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.Refer(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions refer",
		Transform:      transform,
	})
}

func handleCallsActionsReject(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionRejectParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.Reject(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions reject",
		Transform:      transform,
	})
}

func handleCallsActionsResumeRecording(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionResumeRecordingParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.ResumeRecording(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions resume-recording",
		Transform:      transform,
	})
}

func handleCallsActionsSendDtmf(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionSendDtmfParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.SendDtmf(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions send-dtmf",
		Transform:      transform,
	})
}

func handleCallsActionsSendSipInfo(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionSendSipInfoParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.SendSipInfo(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions send-sip-info",
		Transform:      transform,
	})
}

func handleCallsActionsSpeak(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionSpeakParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.Speak(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions speak",
		Transform:      transform,
	})
}

func handleCallsActionsStartAIAssistant(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStartAIAssistantParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StartAIAssistant(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions start-ai-assistant",
		Transform:      transform,
	})
}

func handleCallsActionsStartConversationRelay(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStartConversationRelayParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StartConversationRelay(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions start-conversation-relay",
		Transform:      transform,
	})
}

func handleCallsActionsStartForking(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStartForkingParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StartForking(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions start-forking",
		Transform:      transform,
	})
}

func handleCallsActionsStartNoiseSuppression(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStartNoiseSuppressionParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StartNoiseSuppression(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions start-noise-suppression",
		Transform:      transform,
	})
}

func handleCallsActionsStartPlayback(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStartPlaybackParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StartPlayback(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions start-playback",
		Transform:      transform,
	})
}

func handleCallsActionsStartRecording(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStartRecordingParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StartRecording(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions start-recording",
		Transform:      transform,
	})
}

func handleCallsActionsStartSiprec(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStartSiprecParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StartSiprec(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions start-siprec",
		Transform:      transform,
	})
}

func handleCallsActionsStartStreaming(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStartStreamingParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StartStreaming(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions start-streaming",
		Transform:      transform,
	})
}

func handleCallsActionsStartTranscription(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStartTranscriptionParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StartTranscription(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions start-transcription",
		Transform:      transform,
	})
}

func handleCallsActionsStopAIAssistant(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStopAIAssistantParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StopAIAssistant(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions stop-ai-assistant",
		Transform:      transform,
	})
}

func handleCallsActionsStopConversationRelay(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStopConversationRelayParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StopConversationRelay(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions stop-conversation-relay",
		Transform:      transform,
	})
}

func handleCallsActionsStopForking(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStopForkingParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StopForking(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions stop-forking",
		Transform:      transform,
	})
}

func handleCallsActionsStopGather(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStopGatherParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StopGather(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions stop-gather",
		Transform:      transform,
	})
}

func handleCallsActionsStopNoiseSuppression(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStopNoiseSuppressionParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StopNoiseSuppression(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions stop-noise-suppression",
		Transform:      transform,
	})
}

func handleCallsActionsStopPlayback(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStopPlaybackParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StopPlayback(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions stop-playback",
		Transform:      transform,
	})
}

func handleCallsActionsStopRecording(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStopRecordingParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StopRecording(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions stop-recording",
		Transform:      transform,
	})
}

func handleCallsActionsStopSiprec(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStopSiprecParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StopSiprec(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions stop-siprec",
		Transform:      transform,
	})
}

func handleCallsActionsStopStreaming(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStopStreamingParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StopStreaming(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions stop-streaming",
		Transform:      transform,
	})
}

func handleCallsActionsStopTranscription(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionStopTranscriptionParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.StopTranscription(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions stop-transcription",
		Transform:      transform,
	})
}

func handleCallsActionsSwitchSupervisorRole(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionSwitchSupervisorRoleParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.SwitchSupervisorRole(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions switch-supervisor-role",
		Transform:      transform,
	})
}

func handleCallsActionsTransfer(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionTransferParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.Transfer(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions transfer",
		Transform:      transform,
	})
}

func handleCallsActionsUpdateClientState(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.CallActionUpdateClientStateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Calls.Actions.UpdateClientState(
		ctx,
		cmd.Value("call-control-id").(string),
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
		Title:          "calls:actions update-client-state",
		Transform:      transform,
	})
}
