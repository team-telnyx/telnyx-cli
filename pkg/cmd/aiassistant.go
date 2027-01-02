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

var aiAssistantsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Creates a new AI assistant from the provided configuration, including its model,\ninstructions, and attached tools, and returns the created assistant.",
	Description: "Creates a new AI assistant from the provided configuration, including its model,\ninstructions, and attached tools, and returns the created assistant.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "instructions",
			Usage:    "System instructions for the assistant. These may be templated with [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)",
			Required: true,
			BodyPath: "instructions",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "a2a-agent",
			Usage:    "A2A agents this assistant can delegate to. Tools are not stored here: at the start of every conversation each agent's card is fetched and one tool is derived per skill the card advertises, named `a2a_<name>_<skill_id>`. The following limits are not enforced when the assistant is saved, and anything past them is dropped when the conversation starts: 64 agents per assistant, 64 skills per card, 128 derived tools per assistant, and a 6 second budget for all card fetches combined. An agent whose card cannot be fetched costs the assistant that capability for the conversation; it does not fail the call.",
			Default:  []map[string]any{},
			BodyPath: "a2a_agents",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "avatar-settings",
			Usage:    "Configuration for the Telnyx open-source avatar provider. Use a stock avatar or an organization-owned custom avatar returned by the Avatars API. Discover the available stock catalog with GET /v2/ai/avatars and filter[avatar_type]=stock; follow meta.total_pages to load every page. Set exactly one non-null background selector: `background_id` for a preset, or `background_color` for a solid color. Omit the unused selector or set it to null. Both set, neither set, or an invalid color returns HTTP 400. Saved configurations return only the selected background field. The selected background is composited behind the avatar across the full video frame before video encoding; it applies when a new avatar session starts. Updating the saved configuration does not change an active session.",
			BodyPath: "avatar_settings",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "conversation-flow",
			Usage:    "Conversation flow as supplied by API clients (create / update).\n\nA directed graph of `FlowNodeReq` connected by `FlowEdge`s. Validation\nenforces unique node/edge IDs, that `start_node_id` references a real\nnode, and that every edge's endpoints reference real nodes.",
			BodyPath: "conversation_flow",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "delegation-settings",
			Usage:    "Splits the conversation between a frontend model that talks to the caller and a backend model that does the work. On the GPT-Live route the frontend model cannot call tools at all — when it needs something done it raises a delegation and waits. On the chat completion route the frontend keeps a single `delegate` tool that returns immediately, so the conversation carries on while the backend works. Either way the backend's answer is spoken as commentary or kept as silent context, depending on `speak_results`.",
			BodyPath: "delegation_settings",
		},
		&requestflag.Flag[string]{
			Name:     "description",
			BodyPath: "description",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "dynamic-variables",
			Usage:    "Map of dynamic variables and their default values",
			BodyPath: "dynamic_variables",
		},
		&requestflag.Flag[int64]{
			Name:     "dynamic-variables-webhook-timeout-ms",
			Usage:    "Timeout in milliseconds for the dynamic variables webhook. Must be between 1 and 10000 ms. If the webhook does not respond within this timeout, the call proceeds with default values. See the [dynamic variables guide](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables).",
			Default:  1500,
			BodyPath: "dynamic_variables_webhook_timeout_ms",
		},
		&requestflag.Flag[string]{
			Name:     "dynamic-variables-webhook-url",
			Usage:    "If `dynamic_variables_webhook_url` is set, Telnyx sends a POST request to this URL at the start of the conversation to resolve dynamic variables. **Gotcha:** the webhook response must wrap variables under a top-level `dynamic_variables` object, e.g. `{\"dynamic_variables\": {\"customer_name\": \"Jane\"}}`. Returning a flat object will be ignored and variables will fall back to their defaults. See the [dynamic variables guide](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables) for the full request/response format and timeout behavior.",
			BodyPath: "dynamic_variables_webhook_url",
		},
		&requestflag.Flag[[]string]{
			Name:     "enabled-feature",
			BodyPath: "enabled_features",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "external-llm",
			BodyPath: "external_llm",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "fallback-config",
			BodyPath: "fallback_config",
		},
		&requestflag.Flag[string]{
			Name:     "greeting",
			Usage:    "Text that the assistant will use to start the conversation. This may be templated with [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables). Use an empty string to have the assistant wait for the user to speak first. Use the special value `<assistant-speaks-first-with-model-generated-message>` to have the assistant generate the greeting based on the system instructions.",
			BodyPath: "greeting",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "insight-settings",
			BodyPath: "insight_settings",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "integration",
			Usage:    "Connected integrations attached to the assistant. The catalog of available integrations is at `/ai/integrations`; the user's connected integrations are at `/ai/integrations/connections`. Each item references a catalog integration by `integration_id`.",
			Default:  []map[string]any{},
			BodyPath: "integrations",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "interruption-settings",
			Usage:    "Settings for interruptions and how the assistant decides the user has finished speaking. These timings are most relevant when using non turn-taking transcription models. For turn-taking models like `deepgram/flux`, end-of-turn behavior is controlled by the transcription end-of-turn settings under `transcription.settings` (`eot_threshold`, `eot_timeout_ms`, `eager_eot_threshold`).",
			BodyPath: "interruption_settings",
		},
		&requestflag.Flag[string]{
			Name:     "llm-api-key-ref",
			Usage:    "This is only needed when using third-party inference providers selected by `model`. The `identifier` for an integration secret [/v2/integration_secrets](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret) that refers to your LLM provider's API key. For bring-your-own endpoint authentication, use `external_llm.llm_api_key_ref` instead. Warning: Free plans are unlikely to work with this integration.",
			BodyPath: "llm_api_key_ref",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "mcp-server",
			Usage:    "MCP servers attached to the assistant. Create MCP servers with `/ai/mcp_servers`, then reference them by `id` here.",
			Default:  []map[string]any{},
			BodyPath: "mcp_servers",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "messaging-settings",
			BodyPath: "messaging_settings",
		},
		&requestflag.Flag[string]{
			Name:     "model",
			Usage:    "ID of the model to use when `external_llm` is not set. You can use the [Get models API](https://developers.telnyx.com/api-reference/openai-chat/get-available-models-openai-compatible) to see available models. If `external_llm` is provided, the assistant uses `external_llm` instead of this field. If neither `model` nor `external_llm` is provided, Telnyx applies the default model.",
			BodyPath: "model",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "observability-settings",
			BodyPath: "observability_settings",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "post-conversation-settings",
			Usage:    "Configuration for post-conversation processing. When enabled, the assistant receives one additional LLM turn after the conversation ends, allowing it to execute final tool calls such as sending a summary or updating a record via webhook or function tools. Integration and MCP server tools are not available post-conversation; call-control tools (e.g. hangup, transfer) are also unavailable.",
			BodyPath: "post_conversation_settings",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "privacy-settings",
			BodyPath: "privacy_settings",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "Tags associated with the assistant. Tags can also be managed with the assistant tag endpoints.",
			Default:  []string{},
			BodyPath: "tags",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "telephony-settings",
			BodyPath: "telephony_settings",
		},
		&requestflag.Flag[[]string]{
			Name:     "tool-id",
			Usage:    "IDs of shared tools to attach to the assistant. New integrations should prefer `tool_ids` over inline `tools`.",
			BodyPath: "tool_ids",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "tool",
			Usage:    "Deprecated for new integrations. Inline tool definitions available to the assistant. Prefer `tool_ids` to attach shared tools created with the AI Tools endpoints.",
			BodyPath: "tools",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "transcription",
			BodyPath: "transcription",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "voice-settings",
			BodyPath: "voice_settings",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "websocket-settings",
			Usage:    "Streams conversation and telephony events to a WebSocket server you host, and accepts messages injected back into the conversation. Telnyx opens the connection as a client, once per conversation. Delivery is best effort throughout: while the connection is down events are dropped rather than queued, and no socket failure is ever allowed to affect the call.",
			BodyPath: "websocket_settings",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "widget-settings",
			Usage:    "Configuration settings for the assistant's web widget.",
			BodyPath: "widget_settings",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAIAssistantsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"a2a-agent": {
		&requestflag.InnerFlag[string]{
			Name:       "a2a-agent.name",
			Usage:      "Identifies the agent and seeds the names of the tools derived from its card (`a2a_<name>_<skill_id>`). Characters outside `[A-Za-z0-9_]` are replaced with `_` before the tool name is built, so two agents whose names differ only in punctuation collide and are rejected.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "a2a-agent.url",
			Usage:      "The agent's base URL, or the URL of its agent card. At most 2,048 bytes once UTF-8 encoded. `/.well-known/agent-card.json` is appended to the path unless it already ends in `.json`. Must be an `http://` or `https://` URL for an externally reachable host: internal destinations (`localhost`, private and reserved IP ranges, `.local` domains) are rejected, and the hostname may not contain a `{{...}}` placeholder. Placeholders in the path are allowed.",
			InnerField: "url",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "a2a-agent.async",
			Usage:      "When `true`, the assistant hands the turn straight back to the model and the agent's answer is delivered into the conversation once it arrives, instead of the caller waiting for it in silence.",
			InnerField: "async",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "a2a-agent.headers",
			Usage:      "Headers sent when fetching this agent's card and on every call made to it. Use them to authenticate to the agent.",
			InnerField: "headers",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "a2a-agent.messages",
			Usage:      "Filler messages spoken while a call to this agent is in progress. `request_start` messages are spoken immediately when the call begins. `request_response_delayed` messages are spoken after `timing_ms` has elapsed only if the agent has not answered yet. Filler messages are not used when `async` is `true`.",
			InnerField: "messages",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "a2a-agent.poll-interval-ms",
			Usage:      "How often, in milliseconds, to poll an agent task that has not finished yet. Defaults to 500.",
			InnerField: "poll_interval_ms",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "a2a-agent.timeout-ms",
			Usage:      "Total budget, in milliseconds, for one call to this agent, including any time spent polling a task that is still running. Omit to inherit the assistant's tool timeout.",
			InnerField: "timeout_ms",
		},
	},
	"avatar-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "avatar-settings.avatar-id",
			Usage:      "Stable identifier returned by the Avatars API. Discover available stock IDs with GET /v2/ai/avatars and filter[avatar_type]=stock rather than maintaining a fixed list. Custom avatar IDs use the `avatar_` prefix and must belong to the authenticated organization. The service validates that the selected avatar is available.",
			InnerField: "avatar_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "avatar-settings.model",
			Usage:      "Required avatar model identifier, separate from `avatar_id`. The supported value is `foxtrot-1`. Omission, null, and unsupported model identifiers are rejected.",
			InnerField: "model",
		},
		&requestflag.InnerFlag[string]{
			Name:       "avatar-settings.provider",
			Usage:      "Selects the Telnyx open-source avatar provider.",
			InnerField: "provider",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "avatar-settings.background-color",
			Usage:      "Solid background color to render behind the avatar, as an opaque sRGB value in `#RRGGBB` format such as `#1F1F1F`. Set either `background_color` or `background_id`, never both: use this field for a solid color, or `background_id` for a preset scene. Required when `background_id` is omitted or null. Omit this field or set it to null when `background_id` is set. Accepts uppercase or lowercase hexadecimal digits and returns the saved value in uppercase. Shorthand hex, alpha channels, color names, CSS functions, whitespace, and empty strings are not accepted.",
			InnerField: "background_color",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "avatar-settings.background-id",
			Usage:      "Preset background scene to render behind the avatar. Set either `background_id` or `background_color`, never both: use this field for a preset scene, or `background_color` for a solid color. Required when `background_color` is omitted or null. Omit this field or set it to null when `background_color` is set.",
			InnerField: "background_id",
		},
	},
	"conversation-flow": {
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "conversation-flow.nodes",
			Usage:      "All nodes in the flow. Must contain `start_node_id`. Each node is a prompt node (`type: prompt`), a tool node (`type: tool`), or a speak node (`type: speak`).",
			InnerField: "nodes",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conversation-flow.start-node-id",
			Usage:      "ID of the node where the conversation begins.",
			InnerField: "start_node_id",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "conversation-flow.edges",
			Usage:      "Directed transitions between nodes. May be empty for a single-node flow.",
			InnerField: "edges",
		},
	},
	"delegation-settings": {
		&requestflag.InnerFlag[bool]{
			Name:       "delegation-settings.enabled",
			Usage:      "Whether the assistant delegates work to a backend model. Defaults to `true`: a GPT-Live assistant with delegation disabled can hold a conversation but can never look anything up or run a tool.",
			InnerField: "enabled",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "delegation-settings.external-llm",
			InnerField: "external_llm",
		},
		&requestflag.InnerFlag[string]{
			Name:       "delegation-settings.instructions",
			Usage:      "Extra instructions for the backend model, in addition to the assistant's own. Use this for the business rules the backend needs and the talking model does not.",
			InnerField: "instructions",
		},
		&requestflag.InnerFlag[string]{
			Name:       "delegation-settings.llm-api-key-ref",
			Usage:      "Integration secret identifier for the backend model's API key. Required for models from providers other than Telnyx, OpenAI and Anthropic. A raw `api_key` is rejected rather than ignored, so that no plaintext credential is stored on the assistant.",
			InnerField: "llm_api_key_ref",
		},
		&requestflag.InnerFlag[string]{
			Name:       "delegation-settings.mode",
			Usage:      "Who answers a delegation. `telnyx` runs the backend model on Telnyx with the assistant's own tools, MCP servers and observability. `client` relays the delegation to a server you host over the WebSocket configured in `websocket_settings`: Telnyx sends a `session.delegation.created` frame and waits for your `session.delegation.completed` answer. That answer is text only, since the socket offers no tool vocabulary. If no socket is connected the delegation is refused and the assistant tells the caller it cannot look things up right now. Defaults to `telnyx`.",
			InnerField: "mode",
		},
		&requestflag.InnerFlag[string]{
			Name:       "delegation-settings.model",
			Usage:      "The backend model that answers delegations. Must be a model available for AI Assistants. When enabling `telnyx` delegation, explicitly set this field or `external_llm.model`; a configuration without either backend model is rejected. Only applies when `mode` is `telnyx`.",
			InnerField: "model",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "delegation-settings.speak-results",
			Usage:      "Whether the backend's answer is spoken to the caller. When `true` the result is appended as commentary and paraphrased aloud; when `false` it is kept as silent context that informs later answers without being read out. Defaults to `true`.",
			InnerField: "speak_results",
		},
	},
	"external-llm": {
		&requestflag.InnerFlag[string]{
			Name:       "external-llm.base-url",
			Usage:      "Base URL for the external LLM endpoint.",
			InnerField: "base_url",
		},
		&requestflag.InnerFlag[string]{
			Name:       "external-llm.model",
			Usage:      "Model identifier to use with the external LLM endpoint.",
			InnerField: "model",
		},
		&requestflag.InnerFlag[string]{
			Name:       "external-llm.authentication-method",
			Usage:      "Authentication method used when connecting to the external LLM endpoint.",
			InnerField: "authentication_method",
		},
		&requestflag.InnerFlag[string]{
			Name:       "external-llm.certificate-ref",
			Usage:      "Integration secret identifier for the client certificate used with certificate authentication.",
			InnerField: "certificate_ref",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "external-llm.extra-headers",
			Usage:      "Custom HTTP headers Telnyx sets on every request to the external LLM endpoint, in addition to the authentication header. Keys are header names. A value may contain {{dynamic_variable}} placeholders and {{#integration_secret}}identifier{{/integration_secret}} sections, filled in for each conversation; a header whose variables do not resolve is left out of that request, and every referenced integration secret must exist when the assistant is saved. At most 32 headers. Reserved names are rejected: accept-encoding, authorization, connection, content-encoding, content-length, content-type, cookie, expect, host, keep-alive, proxy-authenticate, proxy-authorization, proxy-connection, set-cookie, te, trailer, transfer-encoding, upgrade, x-host-rewrite, x-request-id, x-trace-id, and any x-telnyx-* or x-stainless-* header; '_' counts as '-' when names are compared. Names must be valid HTTP header names (RFC 7230 token, at most 128 characters) and must not repeat (case-insensitive). Values must be printable ASCII, at most 4096 characters, with no leading or trailing whitespace. Values are stored as configured, so a retrieved assistant returns the template, never a resolved secret.",
			InnerField: "extra_headers",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "external-llm.forward-metadata",
			Usage:      "When `true`, Telnyx forwards the assistant's dynamic variables to the external LLM endpoint as a top-level `extra_metadata` object on the chat completion request body. Defaults to `false`. Example payload sent to the external endpoint: `{\"extra_metadata\": {\"customer_name\": \"Jane\", \"account_id\": \"acct_789\", \"telnyx_agent_target\": \"+13125550100\", \"telnyx_end_user_target\": \"+13125550123\"}}`. Distinct from OpenAI's native `metadata` field, which has its own size and type limits.",
			InnerField: "forward_metadata",
		},
		&requestflag.InnerFlag[string]{
			Name:       "external-llm.llm-api-key-ref",
			Usage:      "Integration secret identifier for the external LLM API key.",
			InnerField: "llm_api_key_ref",
		},
		&requestflag.InnerFlag[string]{
			Name:       "external-llm.token-retrieval-url",
			Usage:      "URL used to retrieve an access token when certificate authentication is enabled.",
			InnerField: "token_retrieval_url",
		},
	},
	"fallback-config": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "fallback-config.external-llm",
			InnerField: "external_llm",
		},
		&requestflag.InnerFlag[string]{
			Name:       "fallback-config.llm-api-key-ref",
			Usage:      "Integration secret identifier for the fallback model API key.",
			InnerField: "llm_api_key_ref",
		},
		&requestflag.InnerFlag[string]{
			Name:       "fallback-config.model",
			Usage:      "Fallback Telnyx-hosted model to use when the primary LLM provider is unavailable.",
			InnerField: "model",
		},
	},
	"insight-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "insight-settings.insight-group-id",
			Usage:      "Reference to an Insight Group. Insights in this group will be run automatically for all the assistant's conversations.",
			InnerField: "insight_group_id",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "insight-settings.model",
			Usage:      "The model that generates the assistant's insights when a conversation ends. It runs every insight in the group, Telnyx-managed insights included. Must be `zai-org/GLM-5.3-Flash` or `meta-llama/Llama-3.3-70B-Instruct`; any other model returns `422`. When omitted on create, it defaults to `zai-org/GLM-5.3-Flash`; when omitted on update, the current model is kept. `null` uses Telnyx's default insight models, which assistants created before this setting have. Insights of messaging conversations, and insights regenerated later, always use Telnyx's default insight models.",
			InnerField: "model",
		},
	},
	"integration": {
		&requestflag.InnerFlag[string]{
			Name:       "integration.integration-id",
			Usage:      "Catalog integration ID to attach. This is the `id` from the integrations catalog at `/ai/integrations` (the same value also appears as `integration_id` on entries returned by `/ai/integrations/connections`). It is **not** the connection-level `id` from `/ai/integrations/connections`.",
			InnerField: "integration_id",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "integration.allowed-list",
			Usage:      "Optional per-assistant allowlist of integration tool names. When omitted or empty, all tools allowed by the connected integration are available to the assistant.",
			InnerField: "allowed_list",
		},
	},
	"interruption-settings": {
		&requestflag.InnerFlag[bool]{
			Name:       "interruption-settings.disable-greeting-interruption",
			Usage:      "When true, disables user interruptions while the assistant greeting is playing.",
			InnerField: "disable_greeting_interruption",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "interruption-settings.enable",
			Usage:      "Whether users can interrupt the assistant while it is speaking.",
			InnerField: "enable",
		},
		&requestflag.InnerFlag[*float64]{
			Name:       "interruption-settings.interrupt-prediction-threshold",
			Usage:      "Interrupt-prediction sensitivity, from 0.0 to 1.0. Set to null or 0.0 to disable interrupt prediction.",
			InnerField: "interrupt_prediction_threshold",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "interruption-settings.start-speaking-plan",
			Usage:      "Controls when the assistant starts speaking after the user stops. These thresholds primarily apply to non turn-taking transcription models. For turn-taking models like `deepgram/flux`, end-of-turn detection is driven by the transcription end-of-turn settings under `transcription.settings` instead.\n\nSending any `start_speaking_plan` object — an empty `{}` included (the stored config fills in field defaults) — engages per-turn transcript matching: on each turn the transcript tail is evaluated against the configured `transcription_endpointing_plan` tiers, and the wait is set to the matching tier's seconds. When the transcript ends without terminal punctuation or a number and `transcription_endpointing_plan` is set, its `on_no_punctuation_seconds` tier applies. Only when no tier matches (`transcription_endpointing_plan` unset or null) does the wait stay on `wait_seconds`. Setting `start_speaking_plan` to `null` (or omitting it) turns per-turn matching off entirely, and the assistant starts speaking as soon as silence is detected.",
			InnerField: "start_speaking_plan",
		},
	},
	"mcp-server": {
		&requestflag.InnerFlag[string]{
			Name:       "mcp-server.id",
			Usage:      "ID of the MCP server to attach. This must be the `id` of an MCP server returned by the `/ai/mcp_servers` endpoints.",
			InnerField: "id",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "mcp-server.allowed-tools",
			Usage:      "Optional per-assistant allowlist of MCP tool names. When omitted, the assistant uses the MCP server's configured `allowed_tools`.",
			InnerField: "allowed_tools",
		},
	},
	"messaging-settings": {
		&requestflag.InnerFlag[int64]{
			Name:       "messaging-settings.conversation-inactivity-minutes",
			Usage:      "If more than this many minutes have passed since the last message, the assistant will start a new conversation instead of continuing the existing one.",
			InnerField: "conversation_inactivity_minutes",
		},
		&requestflag.InnerFlag[string]{
			Name:       "messaging-settings.default-messaging-profile-id",
			Usage:      "Default Messaging Profile used for messaging exchanges with your assistant. This will be created automatically on assistant creation.",
			InnerField: "default_messaging_profile_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "messaging-settings.delivery-status-webhook-url",
			Usage:      "The URL where webhooks related to delivery statused for assistant messages will be sent.",
			InnerField: "delivery_status_webhook_url",
		},
	},
	"observability-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "observability-settings.host",
			InnerField: "host",
		},
		&requestflag.InnerFlag[string]{
			Name:       "observability-settings.prompt-label",
			InnerField: "prompt_label",
		},
		&requestflag.InnerFlag[string]{
			Name:       "observability-settings.prompt-name",
			InnerField: "prompt_name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "observability-settings.prompt-sync",
			Usage:      "Whether to auto-publish the assistant's instructions as a Langfuse prompt.\n\nWhen ENABLED + prompt_name set, every assistant create/update pushes\n`instructions` to Langfuse via create_prompt and stores the returned\nversion in prompt_version.",
			InnerField: "prompt_sync",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "observability-settings.prompt-version",
			InnerField: "prompt_version",
		},
		&requestflag.InnerFlag[string]{
			Name:       "observability-settings.public-key-ref",
			InnerField: "public_key_ref",
		},
		&requestflag.InnerFlag[string]{
			Name:       "observability-settings.secret-key-ref",
			InnerField: "secret_key_ref",
		},
		&requestflag.InnerFlag[string]{
			Name:       "observability-settings.status",
			Usage:      `Allowed values: "enabled", "disabled".`,
			InnerField: "status",
		},
	},
	"post-conversation-settings": {
		&requestflag.InnerFlag[bool]{
			Name:       "post-conversation-settings.enabled",
			Usage:      "Whether post-conversation processing is enabled. When true, the assistant will be invoked after the conversation ends to perform any final tool calls. Defaults to false.",
			InnerField: "enabled",
		},
	},
	"privacy-settings": {
		&requestflag.InnerFlag[bool]{
			Name:       "privacy-settings.data-retention",
			Usage:      "If true, conversation history and insights will be stored. If false, they will not be stored. This in‑tool toggle governs solely the retention of conversation history and insights via the AI assistant. It has no effect on any separate recording, transcription, or storage configuration that you have set at the account, number, or application level. All such external settings remain in force regardless of your selection here.",
			InnerField: "data_retention",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "privacy-settings.in-transit-data-locality",
			Usage:      "Requires this assistant's conversations to be processed inside your organization's data-locality region, rather than only stored there, on every channel: for web chat, every model call of a turn; for voice, the call's model calls and the Telnyx-hosted speech services it uses; for SMS and WhatsApp, the model calls of each turn (how messages travel through carriers is not covered). Covered processing that cannot be handled in region fails rather than being served elsewhere. Enabling it requires a data-locality region with in-region inference (USA, EU, AUS, UAE; see [Inference regions](https://developers.telnyx.com/docs/inference/models/regions)), models for the assistant, its fallback, and any conversation-flow node that overrides the model that are either Telnyx-hosted or a customer-provided `external_llm` endpoint (third-party model providers are refused), and, when `insight_settings.model` is set, an insight model available in that region; the request is rejected otherwise. A voice call fails when it starts if its STT model or TTS voice is not self-hosted by Telnyx, if the assistant uses a speech-to-speech model, or if the call's media is anchored outside the region. URLs Telnyx is configured to call — an `external_llm` endpoint, webhook tools, Voice API callbacks, or a recording storage destination — are followed as-is: Telnyx cannot verify where a customer-supplied URL processes requests, and keeping those steps in your region is your responsibility. Once enabled, send web chat requests and WebSocket or WebRTC conversations to your region's API hostname: one entering the platform in another region is refused rather than forwarded, because forwarding it would already have moved the content across the border. See [Data residency](https://developers.telnyx.com/docs/inference/data-residency#in-region-processing-for-ai-assistants). Defaults to false.",
			InnerField: "in_transit_data_locality",
		},
		&requestflag.InnerFlag[string]{
			Name:       "privacy-settings.pii-redaction",
			Usage:      "Controls redaction of personally identifiable information (PII) from the conversation history that is stored for this assistant. `disabled` (default) stores content as-is. `redact` replaces detected PII with `<PII:type/>` placeholders (e.g. `<PII:name/>`, `<PII:phone/>`) as the stored copies are written: message content (user, assistant, and tool-result messages) and tool-call arguments are redacted when written to conversation history, so the stored transcript, its read-back via the history API, and any insights generated from the stored messages contain the placeholders instead of the PII; response bodies returned by webhook tools are redacted too, as stored in the webhook logs — a per-conversation record separate from the transcript. In the Mission Control Portal this field appears as a \"PII Redaction\" on/off toggle, where Enabled corresponds to `redact`. Redaction runs when the stored copy is written, after the LLM has generated its reply: the live conversation is not redacted, the assistant's tools keep receiving the full (unredacted) values during the call, and the LLM still sees full content in its context window. Call recordings (including any recording layout configured under telephony settings) and the payloads of messages/webhooks delivered during the call are never redacted by this setting. To redact call recordings, use `telephony_settings.recording_settings.redaction`. The set of detected PII types (names, street addresses, phone numbers, email addresses, government identifiers like SSN and driver's license numbers, credit card and bank account numbers, IP addresses, dates of birth, and other identifiers unique to a person) is fixed by Telnyx and cannot be configured or extended per assistant. Redaction applies to voice conversations only. Web chat and SMS/WhatsApp turns build the model's context from the stored history, so they are not redacted: web chat turns (the chat widget's `text-only` mode and the Assistant Chat endpoint) are stored as-is even when this is `redact`, and the insights generated from them keep the original values; assistants with `redact` cannot be used for SMS/WhatsApp messaging (that combination is rejected with a 400 error). Redaction runs only when a message is stored, so enabling it does not redact conversations stored earlier.",
			InnerField: "pii_redaction",
		},
	},
	"telephony-settings": {
		&requestflag.InnerFlag[bool]{
			Name:       "telephony-settings.conversation-ended-full-history",
			Usage:      "When enabled, the `messages` array of the `call.conversation.ended` webhook contains the full conversation history in order: user and assistant turns, assistant tool calls (`tool_calls`), tool results (`role: tool` with `tool_call_id`), and informational `system` and `developer` entries. The assistant's instructions are never included. When disabled, `messages` contains only user and assistant text turns.",
			InnerField: "conversation_ended_full_history",
		},
		&requestflag.InnerFlag[string]{
			Name:       "telephony-settings.default-texml-app-id",
			Usage:      "Default Texml App used for voice calls with your assistant. This will be created automatically on assistant creation.",
			InnerField: "default_texml_app_id",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "telephony-settings.disable-dtmf",
			Usage:      "Disable inbound DTMF for the entire call. Must be set to true if a 'pay' tool is configured anywhere on the assistant — on the main tool array or on any workflow node — enforced at write time.",
			InnerField: "disable_dtmf",
		},
		&requestflag.InnerFlag[string]{
			Name:       "telephony-settings.fallback-destination",
			Usage:      "Destination number or SIP URI to transfer the caller to when the AI conversation ends abnormally, for example because of an assistant-side error, so the caller is not left in dead air. This only fires for abnormal ends: it does not fire when the conversation ends on purpose (the caller hung up, the assistant completed normally, the caller hung up after a relay handoff, or voicemail was detected), and it does not fire when the assistant already transferred or bridged the call.",
			InnerField: "fallback_destination",
		},
		&requestflag.InnerFlag[*int64]{
			Name:       "telephony-settings.greeting-delay-ms",
			Usage:      "Milliseconds to wait after an inbound call is answered before the assistant starts and speaks its greeting. Increase it if the beginning of the greeting is cut off on some connections (for example, WebRTC calls). When unset (`null`), the platform default of 250 ms is used. Set to `0` to start without a delay. Maximum 2000.",
			InnerField: "greeting_delay_ms",
		},
		&requestflag.InnerFlag[string]{
			Name:       "telephony-settings.noise-suppression",
			Usage:      "The noise suppression engine to use. 'aicoustics' is STT-optimized and recommended for AI assistants (configure through noise_suppression_config). Use 'disabled' to turn off noise suppression.",
			InnerField: "noise_suppression",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "telephony-settings.noise-suppression-config",
			Usage:      "Configuration for noise suppression. Applicable fields depend on the engine: 'attenuation_limit' and 'mode' only when noise_suppression is 'deepfilternet'; 'family', 'size' and 'enhancement_level' only when noise_suppression is 'aicoustics'.",
			InnerField: "noise_suppression_config",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "telephony-settings.recording-settings",
			Usage:      "Configuration for call recording format and channel settings.",
			InnerField: "recording_settings",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "telephony-settings.send-conversation-message-events",
			Usage:      "Whether the assistant sends a [`call.conversation.messages_added`](/api-reference/callbacks/call-conversation-messages-added) webhook carrying only the messages added since the previous one, once per conversation turn. A lighter alternative to `send_message_history_updates`, which sends the full history each time. On TeXML the event is delivered as a callback with `CallStatus=conversation_messages_added` to the `conversationMessagesCallback` URL of `<AIAssistant>`, otherwise to the call's `StatusCallback` and every `StatusCallbacks` URL. Only sent when the assistant's data retention is enabled: the messages are reported as they are stored.",
			InnerField: "send_conversation_message_events",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "telephony-settings.send-message-history-updates",
			Usage:      "Whether the assistant sends a `call.ai_gather.message_history_updated` webhook with the full message history every time the conversation history changes. Leave unset to inherit the `send_message_history_updates` value from the `ai_assistant_start` or `gather_using_ai` command that started the conversation. Setting it here is authoritative: `true` turns the webhooks on even when the start command did not request them, and `false` turns them off even when it did. Messages exchanged during a private warm transfer acceptance phase are never included. On TeXML the update is delivered as a callback with `CallStatus=message_history_updated` and the history in `MessageHistory`, to the `conversationMessagesCallback` URL of `<AIAssistant>`, otherwise to the call's `StatusCallback` and every `StatusCallbacks` URL.",
			InnerField: "send_message_history_updates",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "telephony-settings.supports-unauthenticated-web-calls",
			Usage:      "When enabled, allows users to interact with your AI assistant directly from your website without requiring authentication. This is required for FE widgets that work with assistants that have telephony enabled.",
			InnerField: "supports_unauthenticated_web_calls",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "telephony-settings.time-limit-secs",
			Usage:      "Maximum duration in seconds for the AI assistant to participate on the call. When this limit is reached the assistant will be stopped. Stopping the assistant does not itself hang up the call, and what happens next depends on how the assistant is running. On Call Control (ai_assistant_start) the call leg stays connected and continues to be billed until it is hung up (for example with the Hangup call command) or until the call ends for another reason. On TeXML, the assistant's `<Connect><AIAssistant>` instruction ends; in the default TeXML setup for assistants no instructions follow it, so the call is hung up. Your application receives a call.conversation.ended webhook when the assistant stops. This limit does not apply to portions of a call without an active assistant (for instance, a call transferred to a human representative).",
			InnerField: "time_limit_secs",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "telephony-settings.user-idle-reply-secs",
			Usage:      "Duration in seconds of end user silence before the assistant checks in on the user. When this limit is reached the assistant will prompt the user to respond. This is distinct from user_idle_timeout_secs which stops the assistant entirely.",
			InnerField: "user_idle_reply_secs",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "telephony-settings.user-idle-timeout-secs",
			Usage:      "Maximum duration in seconds of end user silence on the call. When this limit is reached the assistant will be stopped. Stopping the assistant does not itself hang up the call, and what happens next depends on how the assistant is running. On Call Control (ai_assistant_start) the call leg stays connected and continues to be billed until it is hung up (for example with the Hangup call command) or until the call ends for another reason. On TeXML, the assistant's `<Connect><AIAssistant>` instruction ends; in the default TeXML setup for assistants no instructions follow it, so the call is hung up. Your application receives a call.conversation.ended webhook when the assistant stops. This limit does not apply to portions of a call without an active assistant (for instance, a call transferred to a human representative).",
			InnerField: "user_idle_timeout_secs",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "telephony-settings.voicemail-detection",
			Usage:      "Configuration for voicemail detection (AMD - Answering Machine Detection) on outgoing calls. These settings only apply if AMD is enabled on the Dial command. See [TeXML Dial documentation](https://developers.telnyx.com/api-reference/texml-rest-commands/initiate-an-outbound-call) for enabling AMD. Recommended settings: MachineDetection=Enable, AsyncAmd=true, DetectionMode=Premium.",
			InnerField: "voicemail_detection",
		},
	},
	"transcription": {
		&requestflag.InnerFlag[string]{
			Name:       "transcription.api-key-ref",
			Usage:      "Integration secret identifier for the key the transcription provider is called with. Required with a community STT engine, whose key belongs to that engine (switching engines needs the new engine's key). Also used for Azure transcription regions that require a customer-provided API key.",
			InnerField: "api_key_ref",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "transcription.challenger",
			Usage:      "A second speech-to-text model that transcribes alongside `transcription.model`, and the rule that decides which transcript the assistant uses.",
			InnerField: "challenger",
		},
		&requestflag.InnerFlag[any]{
			Name:       "transcription.fallback-models",
			Usage:      "Up to 3 streaming models that take over transcription, in this order, when the model in use fails, at the start of a call or mid-call. `model` must be a streaming model too, and must support `language` alongside other models. On update, a list replaces the stored one: omit the field to keep the stored list, or send `null` or `[]` to remove it. When an update changes `model` or `language`, stored fallbacks that no longer fit are removed without an error. Can't be combined with `challenger`, the language booster; to replace a stored language booster, send `challenger: null` in the same request.",
			InnerField: "fallback_models",
		},
		&requestflag.InnerFlag[string]{
			Name:       "transcription.language",
			Usage:      "The language of the audio to be transcribed. If not set, or if set to `auto`, supported models will automatically detect the language. For `deepgram/flux`, supported values are: `auto` (Telnyx language detection controls the language hint), `multi` (no language hint), and language-specific hints `en`, `es`, `fr`, `de`, `hi`, `ru`, `pt`, `ja`, `it`, and `nl`. For `soniox/stt-rt-v4`, `soniox/stt-rt-v5`, and `soniox/stt-rt-v6`, `auto` omits the language hint and lets Soniox auto-detect; ISO 639-1 codes (e.g. `en`, `es`) bias detection toward that language; `settings.language_hints` can pin multiple languages at once instead. For `humain/realtime`, supported values are `ar`, `en`, `codeswitch` (Arabic/English code-switching), and `auto` (resolves server-side to code-switching). Unlike other models, `humain/realtime` does not fall back to `auto` when `language` is omitted — omitting it applies `en` instead. For `reson8/turns`, supported values are `auto` (or unset) for automatic language detection, and the language codes `nl`, `en`, `fr`, `fy`, `de`, `it`, `pl`, `pt`, `es`, and `sv` to fix the transcription language. For `cohere/ar-stt`, supported values are `ar` and `en`; unlike other models, this model does not auto-detect and defaults to `ar` when `language` is omitted. For `speechmatics/linden-1`, there is no auto-detect; set a code from Speechmatics' Realtime language list (67 language codes, including `es-bilingual-en` for Spanish and English bilingual, and the spelling and script variants `en-US`, `en-GB`, `en-AU`, `cmn-Hans`, and `cmn-Hant`; `en` alone uses the default spelling); unset defaults to `en`, while an explicit `auto`, `auto_beta`, or `multi` is rejected with a 400. For `fish/transcribe-stream-2`, supported values are `auto` (the default) and `ar`, `cs`, `da`, `de`, `el`, `en`, `es`, `fa`, `fi`, `fr`, `hi`, `hu`, `id`, `it`, `ja`, `ko`, `mk`, `ms`, `nl`, `pl`, `pt`, `ro`, `ru`, `sv`, `th`, `tl`, `tr`, `vi`, `zh`; Fish Audio detects the language of each turn, so a code is validated but does not change recognition.",
			InnerField: "language",
		},
		&requestflag.InnerFlag[string]{
			Name:       "transcription.model",
			Usage:      "The speech to text model to be used by the voice assistant. All Deepgram models are run on-premise.\n\n- `deepgram/flux` is optimized for turn-taking with multilingual language hints.\n- `deepgram/nova-3` is multilingual with automatic language detection.\n- `deepgram/nova-2` is Deepgram's previous-generation multilingual model.\n- `speechmatics/standard` is a Speechmatics model self-hosted by Telnyx; it supports a fixed set of language packs (including bilingual packs such as `ar_en`) and defaults to `en`.\n- `speechmatics/linden-1` (preview) is a vendor-hosted streaming model with no auto-detect; set `language` from Speechmatics' Realtime language list (defaults to `en`).\n- `azure/fast` is a multilingual Azure transcription model.\n- `assemblyai/stt-3-7-realtime-agent` (AssemblyAI STT-3.7 Realtime Agent) is a multilingual streaming model with configurable turn detection. The legacy aliases `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and `assemblyai/universal-streaming` are still accepted and run the same model.\n- `xai/grok-stt` is a multilingual Grok STT model.\n- `soniox/stt-rt-v4`, `soniox/stt-rt-v5`, and `soniox/stt-rt-v6` are multilingual streaming models with automatic language detection, configurable endpointing, term biasing (`context`), and `language_hints`.\n- `nvidia/parakeet-v3` is a multilingual transcription model with automatic language detection.\n- `omi-health/omi-med-stt-v1` is an English-only medical transcription model (Parakeet-based).\n- `humain/realtime` is a streaming model with native Arabic and Arabic/English code-switching support.\n- `reson8/turns` is a turn-based streaming model covering 10 European languages with automatic language detection.\n- `fish/transcribe-stream-2` is a vendor-hosted turn-based streaming model that detects the language of each turn across 29 languages.\n- `cohere/ar-stt` is a non-streaming Arabic and English transcription model.\n- `telnyx/basira` is a non-streaming Arabic transcription model.\n- Any other `model` is the name of a community STT engine published by another organization or registered by you (its default model is used), or `<engine>/<model>` for one of that engine's own models, called with your own key (`api_key_ref`, required). See [Community STT engines](/docs/voice/stt/community-engines) and the [Community STT Engines API](/api-reference/community-stt-engines/register-a-community-stt-engine).",
			InnerField: "model",
		},
		&requestflag.InnerFlag[string]{
			Name:       "transcription.region",
			Usage:      "Region on third party cloud providers (currently Azure) if using one of their models. Some regions require `api_key_ref`.",
			InnerField: "region",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "transcription.settings",
			InnerField: "settings",
		},
	},
	"voice-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "voice-settings.voice",
			Usage:      "The voice to be used by the voice assistant. Check the full list of [available voices](https://developers.telnyx.com/docs/voice/tts/available-voices) via our voices API.\nTo use ElevenLabs, you must reference your ElevenLabs API key as an integration secret under the `api_key_ref` field. See [integration secrets documentation](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret) for details. For Telnyx voices, use `Telnyx.<model_id>.<voice_id>` (e.g. Telnyx.KokoroTTS.af_heart). For Soniox voices, use `Soniox.tts-rt-v2.<voice_id>` (e.g. Soniox.tts-rt-v2.Emma); every Soniox voice speaks all supported languages. For ElevenLabs voices, use `ElevenLabs.<model_id>.<voice_id>` (e.g. `ElevenLabs.eleven_flash_v2_5.cgSgspJ2msm6clMCkdW9`), with the `ElevenLabs` prefix written exactly as shown. The voice must exist in the ElevenLabs account behind `api_key_ref`, and `<model_id>` must be a model that voice supports: list the exact identifiers with the [Voices API](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices) by passing `provider=elevenlabs` and your ElevenLabs API key. Voices that list no models, such as instant clones and designed voices, also accept `ElevenLabs.<voice_id>`, which uses ElevenLabs' default model. With `eleven_v3` and `eleven_v4` models only `temperature` is applied; `similarity_boost`, `style`, `use_speaker_boost` and `voice_speed` have no effect.\nThe voice portion of the identifier supports [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables) using mustache syntax (e.g. `Telnyx.Ultra.{{voice_id}}`). The variable is resolved at call time from your dynamic variables webhook, allowing you to select the voice dynamically per call.",
			InnerField: "voice",
		},
		&requestflag.InnerFlag[string]{
			Name:       "voice-settings.api-key-ref",
			Usage:      "The `identifier` for an integration secret [/v2/integration_secrets](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret) that refers to your ElevenLabs API key. Warning: Free plans are unlikely to work with this integration.",
			InnerField: "api_key_ref",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "voice-settings.background-audio",
			Usage:      "Optional background audio to play on the call. Use a predefined media bed, or supply a looped MP3 URL. If a media URL is chosen in the portal, customers can preview it before saving.",
			InnerField: "background_audio",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "voice-settings.expressive-mode",
			Usage:      "Enables emotionally expressive speech using SSML emotion tags. When enabled, the assistant uses audio tags like angry, excited, content, and sad to add emotional nuance. Only supported for Telnyx Ultra voices.",
			InnerField: "expressive_mode",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "voice-settings.language",
			Usage:      "Two-letter ISO 639-1 code of the language the voice synthesizes, for example `es`. Applies to Soniox and AssemblyAI voices, which speak every language of their model (AssemblyAI voices speak `en`, `es`, `de`, `fr`, `it`, `pt`). When unset, the voice synthesizes English.",
			InnerField: "language",
		},
		&requestflag.InnerFlag[string]{
			Name:       "voice-settings.language-boost",
			Usage:      "Language hint for speech synthesis. Default is null (no hint). Set to `auto` for automatic language detection. Used by Telnyx Ultra (`Telnyx.Ultra.*`), Telnyx Qwen3TTS (`Telnyx.Qwen3TTS.*`) and MiniMax (`Minimax.*`) voices. The accepted values depend on the voice, and a value the voice does not support is rejected with a `400`. Telnyx Ultra accepts every listed value except `Afrikaans`, `Catalan`, `Chinese,Yue`, `Filipino`, `Nynorsk`, `Persian` and `Slovenian`; `Georgian`, `Kannada`, `Malayalam` and `Tagalog` are accepted only for Telnyx Ultra. Telnyx Qwen3TTS accepts `auto`, `Chinese`, `English`, `French`, `German`, `Italian`, `Japanese`, `Korean`, `Portuguese`, `Russian` and `Spanish`. MiniMax accepts the plain language names except `Bengali`, `Georgian`, `Gujarati`, `Kannada`, `Malayalam`, `Marathi`, `Māori`, `Punjabi`, `Tagalog` and `Telugu`. For any other voice, the API accepts every plain language name except the four that are Telnyx Ultra only; whether the hint has an effect depends on the voice provider. The regional locales in this list are accepted only by Telnyx Ultra voices; other voices reject them with a `400`. Supports dynamic variable templates like `{{caller_language}}`, resolved from the assistant's dynamic variables at fetch time.\n\nOnly Telnyx Ultra voices additionally accept regional locales in `<base>-<REGION>` form (`es-MX`, `en-GB`, `pt-BR`, …) — the regional locales Cartesia's Sonic 3 synthesis supports, used to select an accent where the voice offers one. A regional value is matched case-insensitively and with underscores normalized (`ES-mx` and `es_mx` both save as `es-MX`); a value that is not a supported locale is rejected with a `400`. This list mirrors the accepted regional locales; the plain names above stay accepted.",
			InnerField: "language_boost",
		},
		&requestflag.InnerFlag[any]{
			Name:       "voice-settings.language-voices",
			Usage:      "Per-language voice settings for AI Assistants: when the caller's language is detected, the assistant switches to the matching entry for the rest of the call. Each entry is a voice settings object plus the two-letter ISO 639-1 `language` it applies to; fields the entry leaves unset are inherited from these voice settings, and a detected language with no entry keeps these voice settings. Set `language_voices` only on the assistant's `voice_settings`, not on a conversation-flow node. Voice switching runs only while the transcription language is `auto`, `auto_beta`, or `multi`, and only detections at or above the runtime confidence gate (default 0.7) switch the voice. Entries cannot use OpenAI Live, PersonaPlex, NemotronLabs VoiceChat, or Grok voices, and the same restriction applies to the assistant's own voice: setting `language_voices` is rejected when the assistant's voice is one of these. An entry's `language` must be a language its voice speaks, and for Soniox and AssemblyAI voices it is also the synthesis language. At most 10 entries.",
			InnerField: "language_voices",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "voice-settings.similarity-boost",
			Usage:      "Determines how closely the AI should adhere to the original voice when attempting to replicate it. Only applicable when using ElevenLabs.",
			InnerField: "similarity_boost",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "voice-settings.style",
			Usage:      "Determines the style exaggeration of the voice. Amplifies speaker style but consumes additional resources when set above 0. Only applicable when using ElevenLabs.",
			InnerField: "style",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "voice-settings.temperature",
			Usage:      "Determines how stable the voice is and the randomness between each generation. Lower values create a broader emotional range; higher values produce more consistent, monotonous output. Only applicable when using ElevenLabs, where it sets the voice's stability. When unset, the stability saved on the voice in your ElevenLabs account applies.",
			InnerField: "temperature",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "voice-settings.tool-call-audio",
			Usage:      "Optional sound played to the caller while the assistant runs a tool (for example a webhook or MCP tool). It replaces the background audio until the tool responds, then the background audio resumes. Defaults to null, which plays no sound; send `null` on update to clear it. Not played in conference calls.",
			InnerField: "tool_call_audio",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "voice-settings.use-speaker-boost",
			Usage:      "Amplifies similarity to the original speaker voice. Increases computational load and latency slightly. Only applicable when using ElevenLabs.",
			InnerField: "use_speaker_boost",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "voice-settings.voice-speed",
			Usage:      "The speed of the voice in the range [0.6, 1.5]. 1.0 is the default speed. Larger numbers make the voice faster, smaller numbers make it slower. Applies to Telnyx `Ultra` voices; values outside this range are rejected by the synthesis engine. Soniox voices support a speed range of 0.7 to 1.3. For ElevenLabs voices this sets the ElevenLabs speed, limited to 0.7 to 1.2: values outside that range are clamped to the nearest bound.",
			InnerField: "voice_speed",
		},
	},
	"websocket-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "websocket-settings.auth-ref",
			Usage:      "Integration secret identifier whose value Telnyx sends as an `Authorization: Bearer <value>` header on the upgrade request. Resolved on every connection attempt, so a rotated secret is picked up by the next reconnect.",
			InnerField: "auth_ref",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "websocket-settings.enabled",
			Usage:      "Whether Telnyx opens a WebSocket to `url` for each of this assistant's conversations. Defaults to `false`.",
			InnerField: "enabled",
		},
		&requestflag.InnerFlag[string]{
			Name:       "websocket-settings.url",
			Usage:      "The `ws://` or `wss://` endpoint Telnyx connects to. Required when `enabled` is `true`. Must be externally reachable — localhost, private IP ranges and `.local` domains are rejected.",
			InnerField: "url",
		},
	},
	"widget-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "widget-settings.agent-thinking-text",
			Usage:      "Text displayed while the agent is processing.",
			InnerField: "agent_thinking_text",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "widget-settings.audio-visualizer-config",
			InnerField: "audio_visualizer_config",
		},
		&requestflag.InnerFlag[string]{
			Name:       "widget-settings.default-state",
			Usage:      "The default state of the widget.",
			InnerField: "default_state",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "widget-settings.give-feedback-url",
			Usage:      "URL for users to give feedback.",
			InnerField: "give_feedback_url",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "widget-settings.logo-icon-url",
			Usage:      "URL to a custom logo icon for the widget.",
			InnerField: "logo_icon_url",
		},
		&requestflag.InnerFlag[string]{
			Name:       "widget-settings.position",
			Usage:      "The positioning style for the widget.",
			InnerField: "position",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "widget-settings.report-issue-url",
			Usage:      "URL for users to report issues.",
			InnerField: "report_issue_url",
		},
		&requestflag.InnerFlag[string]{
			Name:       "widget-settings.speak-to-interrupt-text",
			Usage:      "Text prompting users to speak to interrupt.",
			InnerField: "speak_to_interrupt_text",
		},
		&requestflag.InnerFlag[string]{
			Name:       "widget-settings.start-call-text",
			Usage:      "Custom text displayed on the start call button.",
			InnerField: "start_call_text",
		},
		&requestflag.InnerFlag[string]{
			Name:       "widget-settings.theme",
			Usage:      "The visual theme for the widget.",
			InnerField: "theme",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "widget-settings.view-history-url",
			Usage:      "URL to view conversation history.",
			InnerField: "view_history_url",
		},
	},
})

var aiAssistantsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Retrieve an AI Assistant configuration by `assistant_id`.",
	Description: "Retrieve an AI Assistant configuration by `assistant_id`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "assistant-id",
			Required:  true,
			PathParam: "assistant_id",
		},
		&requestflag.Flag[string]{
			Name:      "call-control-id",
			Usage:     "Filter results by call control id.",
			QueryPath: "call_control_id",
		},
		&requestflag.Flag[bool]{
			Name:      "fetch-dynamic-variables-from-webhook",
			Usage:     "Whether to fetch dynamic variables from the configured webhook.",
			Default:   false,
			QueryPath: "fetch_dynamic_variables_from_webhook",
		},
		&requestflag.Flag[string]{
			Name:      "from",
			Usage:     "Start of the filter range.",
			QueryPath: "from",
		},
		&requestflag.Flag[string]{
			Name:      "to",
			Usage:     "End of the filter range.",
			QueryPath: "to",
		},
	},
	Action:          handleAIAssistantsRetrieve,
	HideHelpCommand: true,
}

var aiAssistantsUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:        "update",
	Usage:       "Updates the specified AI assistant's attributes and returns the updated\nassistant. The request can also control how the change is promoted across\nassistant versions. Every update saves a new version, and an assistant keeps at\nmost 10 versions: once it has more, the oldest versions are permanently deleted,\nexcept the main version and any version referenced by a traffic distribution\nrule.",
	Description: "Updates the specified AI assistant's attributes and returns the updated\nassistant. The request can also control how the change is promoted across\nassistant versions. Every update saves a new version, and an assistant keeps at\nmost 10 versions: once it has more, the oldest versions are permanently deleted,\nexcept the main version and any version referenced by a traffic distribution\nrule.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "assistant-id",
			Required:  true,
			PathParam: "assistant_id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "a2a-agent",
			Usage:    "A2A agents this assistant can delegate to. Tools are not stored here: at the start of every conversation each agent's card is fetched and one tool is derived per skill the card advertises, named `a2a_<name>_<skill_id>`. The following limits are not enforced when the assistant is saved, and anything past them is dropped when the conversation starts: 64 agents per assistant, 64 skills per card, 128 derived tools per assistant, and a 6 second budget for all card fetches combined. An agent whose card cannot be fetched costs the assistant that capability for the conversation; it does not fail the call. Omit this field to leave the assistant's agents unchanged; send an empty array to remove them all.",
			BodyPath: "a2a_agents",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "avatar-settings",
			Usage:    "Configuration for the Telnyx open-source avatar provider. Use a stock avatar or an organization-owned custom avatar returned by the Avatars API. Discover the available stock catalog with GET /v2/ai/avatars and filter[avatar_type]=stock; follow meta.total_pages to load every page. Set exactly one non-null background selector: `background_id` for a preset, or `background_color` for a solid color. Omit the unused selector or set it to null. Both set, neither set, or an invalid color returns HTTP 400. Saved configurations return only the selected background field. The selected background is composited behind the avatar across the full video frame before video encoding; it applies when a new avatar session starts. Updating the saved configuration does not change an active session.",
			BodyPath: "avatar_settings",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "conversation-flow",
			Usage:    "Conversation flow as supplied by API clients (create / update).\n\nA directed graph of `FlowNodeReq` connected by `FlowEdge`s. Validation\nenforces unique node/edge IDs, that `start_node_id` references a real\nnode, and that every edge's endpoints reference real nodes.",
			BodyPath: "conversation_flow",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "delegation-settings",
			Usage:    "Splits the conversation between a frontend model that talks to the caller and a backend model that does the work. On the GPT-Live route the frontend model cannot call tools at all — when it needs something done it raises a delegation and waits. On the chat completion route the frontend keeps a single `delegate` tool that returns immediately, so the conversation carries on while the backend works. Either way the backend's answer is spoken as commentary or kept as silent context, depending on `speak_results`.",
			BodyPath: "delegation_settings",
		},
		&requestflag.Flag[string]{
			Name:     "description",
			BodyPath: "description",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "dynamic-variables",
			Usage:    "Map of dynamic variables and their default values",
			BodyPath: "dynamic_variables",
		},
		&requestflag.Flag[int64]{
			Name:     "dynamic-variables-webhook-timeout-ms",
			Usage:    "Timeout in milliseconds for the dynamic variables webhook. Must be between 1 and 10000 ms. If the webhook does not respond within this timeout, the call proceeds with default values. See the [dynamic variables guide](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables).",
			Default:  1500,
			BodyPath: "dynamic_variables_webhook_timeout_ms",
		},
		&requestflag.Flag[string]{
			Name:     "dynamic-variables-webhook-url",
			Usage:    "If `dynamic_variables_webhook_url` is set, Telnyx sends a POST request to this URL at the start of the conversation to resolve dynamic variables. **Gotcha:** the webhook response must wrap variables under a top-level `dynamic_variables` object, e.g. `{\"dynamic_variables\": {\"customer_name\": \"Jane\"}}`. Returning a flat object will be ignored and variables will fall back to their defaults. See the [dynamic variables guide](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables) for the full request/response format and timeout behavior.",
			BodyPath: "dynamic_variables_webhook_url",
		},
		&requestflag.Flag[[]string]{
			Name:     "enabled-feature",
			BodyPath: "enabled_features",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "external-llm",
			BodyPath: "external_llm",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "fallback-config",
			BodyPath: "fallback_config",
		},
		&requestflag.Flag[string]{
			Name:     "greeting",
			Usage:    "Text that the assistant will use to start the conversation. This may be templated with [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables). Use an empty string to have the assistant wait for the user to speak first. Use the special value `<assistant-speaks-first-with-model-generated-message>` to have the assistant generate the greeting based on the system instructions.",
			BodyPath: "greeting",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "insight-settings",
			BodyPath: "insight_settings",
		},
		&requestflag.Flag[string]{
			Name:     "instructions",
			Usage:    "System instructions for the assistant. These may be templated with [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)",
			BodyPath: "instructions",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "integration",
			Usage:    "Connected integrations attached to the assistant. The catalog of available integrations is at `/ai/integrations`; the user's connected integrations are at `/ai/integrations/connections`. Each item references a catalog integration by `integration_id`.",
			Default:  []map[string]any{},
			BodyPath: "integrations",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "interruption-settings",
			Usage:    "Settings for interruptions and how the assistant decides the user has finished speaking. These timings are most relevant when using non turn-taking transcription models. For turn-taking models like `deepgram/flux`, end-of-turn behavior is controlled by the transcription end-of-turn settings under `transcription.settings` (`eot_threshold`, `eot_timeout_ms`, `eager_eot_threshold`).",
			BodyPath: "interruption_settings",
		},
		&requestflag.Flag[string]{
			Name:     "llm-api-key-ref",
			Usage:    "This is only needed when using third-party inference providers selected by `model`. The `identifier` for an integration secret [/v2/integration_secrets](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret) that refers to your LLM provider's API key. For bring-your-own endpoint authentication, use `external_llm.llm_api_key_ref` instead. Warning: Free plans are unlikely to work with this integration.",
			BodyPath: "llm_api_key_ref",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "mcp-server",
			Usage:    "MCP servers attached to the assistant. Create MCP servers with `/ai/mcp_servers`, then reference them by `id` here.",
			Default:  []map[string]any{},
			BodyPath: "mcp_servers",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "messaging-settings",
			BodyPath: "messaging_settings",
		},
		&requestflag.Flag[string]{
			Name:     "model",
			Usage:    "ID of the model to use when `external_llm` is not set. You can use the [Get models API](https://developers.telnyx.com/api-reference/openai-chat/get-available-models-openai-compatible) to see available models. If `external_llm` is provided, the assistant uses `external_llm` instead of this field. If neither `model` nor `external_llm` is provided, Telnyx applies the default model.",
			BodyPath: "model",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			BodyPath: "name",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "observability-settings",
			BodyPath: "observability_settings",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "post-conversation-settings",
			Usage:    "Configuration for post-conversation processing. When enabled, the assistant receives one additional LLM turn after the conversation ends, allowing it to execute final tool calls such as sending a summary or updating a record via webhook or function tools. Integration and MCP server tools are not available post-conversation; call-control tools (e.g. hangup, transfer) are also unavailable.",
			BodyPath: "post_conversation_settings",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "privacy-settings",
			BodyPath: "privacy_settings",
		},
		&requestflag.Flag[bool]{
			Name:     "promote-to-main",
			Usage:    "Indicates whether the assistant should be promoted to the main version. Defaults to true.",
			Default:  true,
			BodyPath: "promote_to_main",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "Tags associated with the assistant. Tags can also be managed with the assistant tag endpoints.",
			Default:  []string{},
			BodyPath: "tags",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "telephony-settings",
			BodyPath: "telephony_settings",
		},
		&requestflag.Flag[[]string]{
			Name:     "tool-id",
			Usage:    "IDs of shared tools to attach to the assistant. New integrations should prefer `tool_ids` over inline `tools`. On update, a sent `tool_ids` array fully replaces the assistant's attached shared tools; omit the field to leave them unchanged. Single-instance tool types are counted across inline `tools` and `tool_ids` combined, so attaching a shared tool of such a type when an instance already exists returns HTTP 400 with error code 10015.",
			BodyPath: "tool_ids",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "tool",
			Usage:    "Deprecated for new integrations. Inline tool definitions available to the assistant. Prefer `tool_ids` to attach shared tools created with the AI Tools endpoints. On update, a sent `tools` array fully replaces the assistant's inline tools; omit the field to leave the inline tools unchanged. Each tool type except `function`, `webhook`, and `client_side_tool` allows at most one instance per assistant, counted across inline `tools` and shared `tool_ids` combined — sending a duplicate of such a type returns HTTP 400 with error code 10015. Responses merge shared tools into `tools` with `shared: true`; when updating, omit those tools from the `tools` array and manage them through `tool_ids` instead.",
			BodyPath: "tools",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "transcription",
			BodyPath: "transcription",
		},
		&requestflag.Flag[string]{
			Name:     "version-name",
			Usage:    "Human-readable name for the assistant version.",
			Default:  "New assistant",
			BodyPath: "version_name",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "voice-settings",
			BodyPath: "voice_settings",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "websocket-settings",
			Usage:    "Streams conversation and telephony events to a WebSocket server you host, and accepts messages injected back into the conversation. Telnyx opens the connection as a client, once per conversation. Delivery is best effort throughout: while the connection is down events are dropped rather than queued, and no socket failure is ever allowed to affect the call.",
			BodyPath: "websocket_settings",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "widget-settings",
			Usage:    "Configuration settings for the assistant's web widget.",
			BodyPath: "widget_settings",
		},
	},
	Action:          handleAIAssistantsUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"a2a-agent": {
		&requestflag.InnerFlag[string]{
			Name:       "a2a-agent.name",
			Usage:      "Identifies the agent and seeds the names of the tools derived from its card (`a2a_<name>_<skill_id>`). Characters outside `[A-Za-z0-9_]` are replaced with `_` before the tool name is built, so two agents whose names differ only in punctuation collide and are rejected.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "a2a-agent.url",
			Usage:      "The agent's base URL, or the URL of its agent card. At most 2,048 bytes once UTF-8 encoded. `/.well-known/agent-card.json` is appended to the path unless it already ends in `.json`. Must be an `http://` or `https://` URL for an externally reachable host: internal destinations (`localhost`, private and reserved IP ranges, `.local` domains) are rejected, and the hostname may not contain a `{{...}}` placeholder. Placeholders in the path are allowed.",
			InnerField: "url",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "a2a-agent.async",
			Usage:      "When `true`, the assistant hands the turn straight back to the model and the agent's answer is delivered into the conversation once it arrives, instead of the caller waiting for it in silence.",
			InnerField: "async",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "a2a-agent.headers",
			Usage:      "Headers sent when fetching this agent's card and on every call made to it. Use them to authenticate to the agent.",
			InnerField: "headers",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "a2a-agent.messages",
			Usage:      "Filler messages spoken while a call to this agent is in progress. `request_start` messages are spoken immediately when the call begins. `request_response_delayed` messages are spoken after `timing_ms` has elapsed only if the agent has not answered yet. Filler messages are not used when `async` is `true`.",
			InnerField: "messages",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "a2a-agent.poll-interval-ms",
			Usage:      "How often, in milliseconds, to poll an agent task that has not finished yet. Defaults to 500.",
			InnerField: "poll_interval_ms",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "a2a-agent.timeout-ms",
			Usage:      "Total budget, in milliseconds, for one call to this agent, including any time spent polling a task that is still running. Omit to inherit the assistant's tool timeout.",
			InnerField: "timeout_ms",
		},
	},
	"avatar-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "avatar-settings.avatar-id",
			Usage:      "Stable identifier returned by the Avatars API. Discover available stock IDs with GET /v2/ai/avatars and filter[avatar_type]=stock rather than maintaining a fixed list. Custom avatar IDs use the `avatar_` prefix and must belong to the authenticated organization. The service validates that the selected avatar is available.",
			InnerField: "avatar_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "avatar-settings.model",
			Usage:      "Required avatar model identifier, separate from `avatar_id`. The supported value is `foxtrot-1`. Omission, null, and unsupported model identifiers are rejected.",
			InnerField: "model",
		},
		&requestflag.InnerFlag[string]{
			Name:       "avatar-settings.provider",
			Usage:      "Selects the Telnyx open-source avatar provider.",
			InnerField: "provider",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "avatar-settings.background-color",
			Usage:      "Solid background color to render behind the avatar, as an opaque sRGB value in `#RRGGBB` format such as `#1F1F1F`. Set either `background_color` or `background_id`, never both: use this field for a solid color, or `background_id` for a preset scene. Required when `background_id` is omitted or null. Omit this field or set it to null when `background_id` is set. Accepts uppercase or lowercase hexadecimal digits and returns the saved value in uppercase. Shorthand hex, alpha channels, color names, CSS functions, whitespace, and empty strings are not accepted.",
			InnerField: "background_color",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "avatar-settings.background-id",
			Usage:      "Preset background scene to render behind the avatar. Set either `background_id` or `background_color`, never both: use this field for a preset scene, or `background_color` for a solid color. Required when `background_color` is omitted or null. Omit this field or set it to null when `background_color` is set.",
			InnerField: "background_id",
		},
	},
	"conversation-flow": {
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "conversation-flow.nodes",
			Usage:      "All nodes in the flow. Must contain `start_node_id`. Each node is a prompt node (`type: prompt`), a tool node (`type: tool`), or a speak node (`type: speak`).",
			InnerField: "nodes",
		},
		&requestflag.InnerFlag[string]{
			Name:       "conversation-flow.start-node-id",
			Usage:      "ID of the node where the conversation begins.",
			InnerField: "start_node_id",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "conversation-flow.edges",
			Usage:      "Directed transitions between nodes. May be empty for a single-node flow.",
			InnerField: "edges",
		},
	},
	"delegation-settings": {
		&requestflag.InnerFlag[bool]{
			Name:       "delegation-settings.enabled",
			Usage:      "Whether the assistant delegates work to a backend model. Defaults to `true`: a GPT-Live assistant with delegation disabled can hold a conversation but can never look anything up or run a tool.",
			InnerField: "enabled",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "delegation-settings.external-llm",
			InnerField: "external_llm",
		},
		&requestflag.InnerFlag[string]{
			Name:       "delegation-settings.instructions",
			Usage:      "Extra instructions for the backend model, in addition to the assistant's own. Use this for the business rules the backend needs and the talking model does not.",
			InnerField: "instructions",
		},
		&requestflag.InnerFlag[string]{
			Name:       "delegation-settings.llm-api-key-ref",
			Usage:      "Integration secret identifier for the backend model's API key. Required for models from providers other than Telnyx, OpenAI and Anthropic. A raw `api_key` is rejected rather than ignored, so that no plaintext credential is stored on the assistant.",
			InnerField: "llm_api_key_ref",
		},
		&requestflag.InnerFlag[string]{
			Name:       "delegation-settings.mode",
			Usage:      "Who answers a delegation. `telnyx` runs the backend model on Telnyx with the assistant's own tools, MCP servers and observability. `client` relays the delegation to a server you host over the WebSocket configured in `websocket_settings`: Telnyx sends a `session.delegation.created` frame and waits for your `session.delegation.completed` answer. That answer is text only, since the socket offers no tool vocabulary. If no socket is connected the delegation is refused and the assistant tells the caller it cannot look things up right now. Defaults to `telnyx`.",
			InnerField: "mode",
		},
		&requestflag.InnerFlag[string]{
			Name:       "delegation-settings.model",
			Usage:      "The backend model that answers delegations. Must be a model available for AI Assistants. When enabling `telnyx` delegation, explicitly set this field or `external_llm.model`; a configuration without either backend model is rejected. Only applies when `mode` is `telnyx`.",
			InnerField: "model",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "delegation-settings.speak-results",
			Usage:      "Whether the backend's answer is spoken to the caller. When `true` the result is appended as commentary and paraphrased aloud; when `false` it is kept as silent context that informs later answers without being read out. Defaults to `true`.",
			InnerField: "speak_results",
		},
	},
	"external-llm": {
		&requestflag.InnerFlag[string]{
			Name:       "external-llm.base-url",
			Usage:      "Base URL for the external LLM endpoint.",
			InnerField: "base_url",
		},
		&requestflag.InnerFlag[string]{
			Name:       "external-llm.model",
			Usage:      "Model identifier to use with the external LLM endpoint.",
			InnerField: "model",
		},
		&requestflag.InnerFlag[string]{
			Name:       "external-llm.authentication-method",
			Usage:      "Authentication method used when connecting to the external LLM endpoint.",
			InnerField: "authentication_method",
		},
		&requestflag.InnerFlag[string]{
			Name:       "external-llm.certificate-ref",
			Usage:      "Integration secret identifier for the client certificate used with certificate authentication.",
			InnerField: "certificate_ref",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "external-llm.extra-headers",
			Usage:      "Custom HTTP headers Telnyx sets on every request to the external LLM endpoint, in addition to the authentication header. Keys are header names. A value may contain {{dynamic_variable}} placeholders and {{#integration_secret}}identifier{{/integration_secret}} sections, filled in for each conversation; a header whose variables do not resolve is left out of that request, and every referenced integration secret must exist when the assistant is saved. At most 32 headers. Reserved names are rejected: accept-encoding, authorization, connection, content-encoding, content-length, content-type, cookie, expect, host, keep-alive, proxy-authenticate, proxy-authorization, proxy-connection, set-cookie, te, trailer, transfer-encoding, upgrade, x-host-rewrite, x-request-id, x-trace-id, and any x-telnyx-* or x-stainless-* header; '_' counts as '-' when names are compared. Names must be valid HTTP header names (RFC 7230 token, at most 128 characters) and must not repeat (case-insensitive). Values must be printable ASCII, at most 4096 characters, with no leading or trailing whitespace. Values are stored as configured, so a retrieved assistant returns the template, never a resolved secret.",
			InnerField: "extra_headers",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "external-llm.forward-metadata",
			Usage:      "When `true`, Telnyx forwards the assistant's dynamic variables to the external LLM endpoint as a top-level `extra_metadata` object on the chat completion request body. Defaults to `false`. Example payload sent to the external endpoint: `{\"extra_metadata\": {\"customer_name\": \"Jane\", \"account_id\": \"acct_789\", \"telnyx_agent_target\": \"+13125550100\", \"telnyx_end_user_target\": \"+13125550123\"}}`. Distinct from OpenAI's native `metadata` field, which has its own size and type limits.",
			InnerField: "forward_metadata",
		},
		&requestflag.InnerFlag[string]{
			Name:       "external-llm.llm-api-key-ref",
			Usage:      "Integration secret identifier for the external LLM API key.",
			InnerField: "llm_api_key_ref",
		},
		&requestflag.InnerFlag[string]{
			Name:       "external-llm.token-retrieval-url",
			Usage:      "URL used to retrieve an access token when certificate authentication is enabled.",
			InnerField: "token_retrieval_url",
		},
	},
	"fallback-config": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "fallback-config.external-llm",
			InnerField: "external_llm",
		},
		&requestflag.InnerFlag[string]{
			Name:       "fallback-config.llm-api-key-ref",
			Usage:      "Integration secret identifier for the fallback model API key.",
			InnerField: "llm_api_key_ref",
		},
		&requestflag.InnerFlag[string]{
			Name:       "fallback-config.model",
			Usage:      "Fallback Telnyx-hosted model to use when the primary LLM provider is unavailable.",
			InnerField: "model",
		},
	},
	"insight-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "insight-settings.insight-group-id",
			Usage:      "Reference to an Insight Group. Insights in this group will be run automatically for all the assistant's conversations.",
			InnerField: "insight_group_id",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "insight-settings.model",
			Usage:      "The model that generates the assistant's insights when a conversation ends. It runs every insight in the group, Telnyx-managed insights included. Must be `zai-org/GLM-5.3-Flash` or `meta-llama/Llama-3.3-70B-Instruct`; any other model returns `422`. When omitted on create, it defaults to `zai-org/GLM-5.3-Flash`; when omitted on update, the current model is kept. `null` uses Telnyx's default insight models, which assistants created before this setting have. Insights of messaging conversations, and insights regenerated later, always use Telnyx's default insight models.",
			InnerField: "model",
		},
	},
	"integration": {
		&requestflag.InnerFlag[string]{
			Name:       "integration.integration-id",
			Usage:      "Catalog integration ID to attach. This is the `id` from the integrations catalog at `/ai/integrations` (the same value also appears as `integration_id` on entries returned by `/ai/integrations/connections`). It is **not** the connection-level `id` from `/ai/integrations/connections`.",
			InnerField: "integration_id",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "integration.allowed-list",
			Usage:      "Optional per-assistant allowlist of integration tool names. When omitted or empty, all tools allowed by the connected integration are available to the assistant.",
			InnerField: "allowed_list",
		},
	},
	"interruption-settings": {
		&requestflag.InnerFlag[bool]{
			Name:       "interruption-settings.disable-greeting-interruption",
			Usage:      "When true, disables user interruptions while the assistant greeting is playing.",
			InnerField: "disable_greeting_interruption",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "interruption-settings.enable",
			Usage:      "Whether users can interrupt the assistant while it is speaking.",
			InnerField: "enable",
		},
		&requestflag.InnerFlag[*float64]{
			Name:       "interruption-settings.interrupt-prediction-threshold",
			Usage:      "Interrupt-prediction sensitivity, from 0.0 to 1.0. Set to null or 0.0 to disable interrupt prediction.",
			InnerField: "interrupt_prediction_threshold",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "interruption-settings.start-speaking-plan",
			Usage:      "Controls when the assistant starts speaking after the user stops. These thresholds primarily apply to non turn-taking transcription models. For turn-taking models like `deepgram/flux`, end-of-turn detection is driven by the transcription end-of-turn settings under `transcription.settings` instead.\n\nSending any `start_speaking_plan` object — an empty `{}` included (the stored config fills in field defaults) — engages per-turn transcript matching: on each turn the transcript tail is evaluated against the configured `transcription_endpointing_plan` tiers, and the wait is set to the matching tier's seconds. When the transcript ends without terminal punctuation or a number and `transcription_endpointing_plan` is set, its `on_no_punctuation_seconds` tier applies. Only when no tier matches (`transcription_endpointing_plan` unset or null) does the wait stay on `wait_seconds`. Setting `start_speaking_plan` to `null` (or omitting it) turns per-turn matching off entirely, and the assistant starts speaking as soon as silence is detected.",
			InnerField: "start_speaking_plan",
		},
	},
	"mcp-server": {
		&requestflag.InnerFlag[string]{
			Name:       "mcp-server.id",
			Usage:      "ID of the MCP server to attach. This must be the `id` of an MCP server returned by the `/ai/mcp_servers` endpoints.",
			InnerField: "id",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "mcp-server.allowed-tools",
			Usage:      "Optional per-assistant allowlist of MCP tool names. When omitted, the assistant uses the MCP server's configured `allowed_tools`.",
			InnerField: "allowed_tools",
		},
	},
	"messaging-settings": {
		&requestflag.InnerFlag[int64]{
			Name:       "messaging-settings.conversation-inactivity-minutes",
			Usage:      "If more than this many minutes have passed since the last message, the assistant will start a new conversation instead of continuing the existing one.",
			InnerField: "conversation_inactivity_minutes",
		},
		&requestflag.InnerFlag[string]{
			Name:       "messaging-settings.default-messaging-profile-id",
			Usage:      "Default Messaging Profile used for messaging exchanges with your assistant. This will be created automatically on assistant creation.",
			InnerField: "default_messaging_profile_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "messaging-settings.delivery-status-webhook-url",
			Usage:      "The URL where webhooks related to delivery statused for assistant messages will be sent.",
			InnerField: "delivery_status_webhook_url",
		},
	},
	"observability-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "observability-settings.host",
			InnerField: "host",
		},
		&requestflag.InnerFlag[string]{
			Name:       "observability-settings.prompt-label",
			InnerField: "prompt_label",
		},
		&requestflag.InnerFlag[string]{
			Name:       "observability-settings.prompt-name",
			InnerField: "prompt_name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "observability-settings.prompt-sync",
			Usage:      "Whether to auto-publish the assistant's instructions as a Langfuse prompt.\n\nWhen ENABLED + prompt_name set, every assistant create/update pushes\n`instructions` to Langfuse via create_prompt and stores the returned\nversion in prompt_version.",
			InnerField: "prompt_sync",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "observability-settings.prompt-version",
			InnerField: "prompt_version",
		},
		&requestflag.InnerFlag[string]{
			Name:       "observability-settings.public-key-ref",
			InnerField: "public_key_ref",
		},
		&requestflag.InnerFlag[string]{
			Name:       "observability-settings.secret-key-ref",
			InnerField: "secret_key_ref",
		},
		&requestflag.InnerFlag[string]{
			Name:       "observability-settings.status",
			Usage:      `Allowed values: "enabled", "disabled".`,
			InnerField: "status",
		},
	},
	"post-conversation-settings": {
		&requestflag.InnerFlag[bool]{
			Name:       "post-conversation-settings.enabled",
			Usage:      "Whether post-conversation processing is enabled. When true, the assistant will be invoked after the conversation ends to perform any final tool calls. Defaults to false.",
			InnerField: "enabled",
		},
	},
	"privacy-settings": {
		&requestflag.InnerFlag[bool]{
			Name:       "privacy-settings.data-retention",
			Usage:      "If true, conversation history and insights will be stored. If false, they will not be stored. This in‑tool toggle governs solely the retention of conversation history and insights via the AI assistant. It has no effect on any separate recording, transcription, or storage configuration that you have set at the account, number, or application level. All such external settings remain in force regardless of your selection here.",
			InnerField: "data_retention",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "privacy-settings.in-transit-data-locality",
			Usage:      "Requires this assistant's conversations to be processed inside your organization's data-locality region, rather than only stored there, on every channel: for web chat, every model call of a turn; for voice, the call's model calls and the Telnyx-hosted speech services it uses; for SMS and WhatsApp, the model calls of each turn (how messages travel through carriers is not covered). Covered processing that cannot be handled in region fails rather than being served elsewhere. Enabling it requires a data-locality region with in-region inference (USA, EU, AUS, UAE; see [Inference regions](https://developers.telnyx.com/docs/inference/models/regions)), models for the assistant, its fallback, and any conversation-flow node that overrides the model that are either Telnyx-hosted or a customer-provided `external_llm` endpoint (third-party model providers are refused), and, when `insight_settings.model` is set, an insight model available in that region; the request is rejected otherwise. A voice call fails when it starts if its STT model or TTS voice is not self-hosted by Telnyx, if the assistant uses a speech-to-speech model, or if the call's media is anchored outside the region. URLs Telnyx is configured to call — an `external_llm` endpoint, webhook tools, Voice API callbacks, or a recording storage destination — are followed as-is: Telnyx cannot verify where a customer-supplied URL processes requests, and keeping those steps in your region is your responsibility. Once enabled, send web chat requests and WebSocket or WebRTC conversations to your region's API hostname: one entering the platform in another region is refused rather than forwarded, because forwarding it would already have moved the content across the border. See [Data residency](https://developers.telnyx.com/docs/inference/data-residency#in-region-processing-for-ai-assistants). Defaults to false.",
			InnerField: "in_transit_data_locality",
		},
		&requestflag.InnerFlag[string]{
			Name:       "privacy-settings.pii-redaction",
			Usage:      "Controls redaction of personally identifiable information (PII) from the conversation history that is stored for this assistant. `disabled` (default) stores content as-is. `redact` replaces detected PII with `<PII:type/>` placeholders (e.g. `<PII:name/>`, `<PII:phone/>`) as the stored copies are written: message content (user, assistant, and tool-result messages) and tool-call arguments are redacted when written to conversation history, so the stored transcript, its read-back via the history API, and any insights generated from the stored messages contain the placeholders instead of the PII; response bodies returned by webhook tools are redacted too, as stored in the webhook logs — a per-conversation record separate from the transcript. In the Mission Control Portal this field appears as a \"PII Redaction\" on/off toggle, where Enabled corresponds to `redact`. Redaction runs when the stored copy is written, after the LLM has generated its reply: the live conversation is not redacted, the assistant's tools keep receiving the full (unredacted) values during the call, and the LLM still sees full content in its context window. Call recordings (including any recording layout configured under telephony settings) and the payloads of messages/webhooks delivered during the call are never redacted by this setting. To redact call recordings, use `telephony_settings.recording_settings.redaction`. The set of detected PII types (names, street addresses, phone numbers, email addresses, government identifiers like SSN and driver's license numbers, credit card and bank account numbers, IP addresses, dates of birth, and other identifiers unique to a person) is fixed by Telnyx and cannot be configured or extended per assistant. Redaction applies to voice conversations only. Web chat and SMS/WhatsApp turns build the model's context from the stored history, so they are not redacted: web chat turns (the chat widget's `text-only` mode and the Assistant Chat endpoint) are stored as-is even when this is `redact`, and the insights generated from them keep the original values; assistants with `redact` cannot be used for SMS/WhatsApp messaging (that combination is rejected with a 400 error). Redaction runs only when a message is stored, so enabling it does not redact conversations stored earlier.",
			InnerField: "pii_redaction",
		},
	},
	"telephony-settings": {
		&requestflag.InnerFlag[bool]{
			Name:       "telephony-settings.conversation-ended-full-history",
			Usage:      "When enabled, the `messages` array of the `call.conversation.ended` webhook contains the full conversation history in order: user and assistant turns, assistant tool calls (`tool_calls`), tool results (`role: tool` with `tool_call_id`), and informational `system` and `developer` entries. The assistant's instructions are never included. When disabled, `messages` contains only user and assistant text turns.",
			InnerField: "conversation_ended_full_history",
		},
		&requestflag.InnerFlag[string]{
			Name:       "telephony-settings.default-texml-app-id",
			Usage:      "Default Texml App used for voice calls with your assistant. This will be created automatically on assistant creation.",
			InnerField: "default_texml_app_id",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "telephony-settings.disable-dtmf",
			Usage:      "Disable inbound DTMF for the entire call. Must be set to true if a 'pay' tool is configured anywhere on the assistant — on the main tool array or on any workflow node — enforced at write time.",
			InnerField: "disable_dtmf",
		},
		&requestflag.InnerFlag[string]{
			Name:       "telephony-settings.fallback-destination",
			Usage:      "Destination number or SIP URI to transfer the caller to when the AI conversation ends abnormally, for example because of an assistant-side error, so the caller is not left in dead air. This only fires for abnormal ends: it does not fire when the conversation ends on purpose (the caller hung up, the assistant completed normally, the caller hung up after a relay handoff, or voicemail was detected), and it does not fire when the assistant already transferred or bridged the call.",
			InnerField: "fallback_destination",
		},
		&requestflag.InnerFlag[*int64]{
			Name:       "telephony-settings.greeting-delay-ms",
			Usage:      "Milliseconds to wait after an inbound call is answered before the assistant starts and speaks its greeting. Increase it if the beginning of the greeting is cut off on some connections (for example, WebRTC calls). When unset (`null`), the platform default of 250 ms is used. Set to `0` to start without a delay. Maximum 2000.",
			InnerField: "greeting_delay_ms",
		},
		&requestflag.InnerFlag[string]{
			Name:       "telephony-settings.noise-suppression",
			Usage:      "The noise suppression engine to use. 'aicoustics' is STT-optimized and recommended for AI assistants (configure through noise_suppression_config). Use 'disabled' to turn off noise suppression.",
			InnerField: "noise_suppression",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "telephony-settings.noise-suppression-config",
			Usage:      "Configuration for noise suppression. Applicable fields depend on the engine: 'attenuation_limit' and 'mode' only when noise_suppression is 'deepfilternet'; 'family', 'size' and 'enhancement_level' only when noise_suppression is 'aicoustics'.",
			InnerField: "noise_suppression_config",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "telephony-settings.recording-settings",
			Usage:      "Configuration for call recording format and channel settings.",
			InnerField: "recording_settings",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "telephony-settings.send-conversation-message-events",
			Usage:      "Whether the assistant sends a [`call.conversation.messages_added`](/api-reference/callbacks/call-conversation-messages-added) webhook carrying only the messages added since the previous one, once per conversation turn. A lighter alternative to `send_message_history_updates`, which sends the full history each time. On TeXML the event is delivered as a callback with `CallStatus=conversation_messages_added` to the `conversationMessagesCallback` URL of `<AIAssistant>`, otherwise to the call's `StatusCallback` and every `StatusCallbacks` URL. Only sent when the assistant's data retention is enabled: the messages are reported as they are stored.",
			InnerField: "send_conversation_message_events",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "telephony-settings.send-message-history-updates",
			Usage:      "Whether the assistant sends a `call.ai_gather.message_history_updated` webhook with the full message history every time the conversation history changes. Leave unset to inherit the `send_message_history_updates` value from the `ai_assistant_start` or `gather_using_ai` command that started the conversation. Setting it here is authoritative: `true` turns the webhooks on even when the start command did not request them, and `false` turns them off even when it did. Messages exchanged during a private warm transfer acceptance phase are never included. On TeXML the update is delivered as a callback with `CallStatus=message_history_updated` and the history in `MessageHistory`, to the `conversationMessagesCallback` URL of `<AIAssistant>`, otherwise to the call's `StatusCallback` and every `StatusCallbacks` URL.",
			InnerField: "send_message_history_updates",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "telephony-settings.supports-unauthenticated-web-calls",
			Usage:      "When enabled, allows users to interact with your AI assistant directly from your website without requiring authentication. This is required for FE widgets that work with assistants that have telephony enabled.",
			InnerField: "supports_unauthenticated_web_calls",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "telephony-settings.time-limit-secs",
			Usage:      "Maximum duration in seconds for the AI assistant to participate on the call. When this limit is reached the assistant will be stopped. Stopping the assistant does not itself hang up the call, and what happens next depends on how the assistant is running. On Call Control (ai_assistant_start) the call leg stays connected and continues to be billed until it is hung up (for example with the Hangup call command) or until the call ends for another reason. On TeXML, the assistant's `<Connect><AIAssistant>` instruction ends; in the default TeXML setup for assistants no instructions follow it, so the call is hung up. Your application receives a call.conversation.ended webhook when the assistant stops. This limit does not apply to portions of a call without an active assistant (for instance, a call transferred to a human representative).",
			InnerField: "time_limit_secs",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "telephony-settings.user-idle-reply-secs",
			Usage:      "Duration in seconds of end user silence before the assistant checks in on the user. When this limit is reached the assistant will prompt the user to respond. This is distinct from user_idle_timeout_secs which stops the assistant entirely.",
			InnerField: "user_idle_reply_secs",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "telephony-settings.user-idle-timeout-secs",
			Usage:      "Maximum duration in seconds of end user silence on the call. When this limit is reached the assistant will be stopped. Stopping the assistant does not itself hang up the call, and what happens next depends on how the assistant is running. On Call Control (ai_assistant_start) the call leg stays connected and continues to be billed until it is hung up (for example with the Hangup call command) or until the call ends for another reason. On TeXML, the assistant's `<Connect><AIAssistant>` instruction ends; in the default TeXML setup for assistants no instructions follow it, so the call is hung up. Your application receives a call.conversation.ended webhook when the assistant stops. This limit does not apply to portions of a call without an active assistant (for instance, a call transferred to a human representative).",
			InnerField: "user_idle_timeout_secs",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "telephony-settings.voicemail-detection",
			Usage:      "Configuration for voicemail detection (AMD - Answering Machine Detection) on outgoing calls. These settings only apply if AMD is enabled on the Dial command. See [TeXML Dial documentation](https://developers.telnyx.com/api-reference/texml-rest-commands/initiate-an-outbound-call) for enabling AMD. Recommended settings: MachineDetection=Enable, AsyncAmd=true, DetectionMode=Premium.",
			InnerField: "voicemail_detection",
		},
	},
	"transcription": {
		&requestflag.InnerFlag[string]{
			Name:       "transcription.api-key-ref",
			Usage:      "Integration secret identifier for the key the transcription provider is called with. Required with a community STT engine, whose key belongs to that engine (switching engines needs the new engine's key). Also used for Azure transcription regions that require a customer-provided API key.",
			InnerField: "api_key_ref",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "transcription.challenger",
			Usage:      "A second speech-to-text model that transcribes alongside `transcription.model`, and the rule that decides which transcript the assistant uses.",
			InnerField: "challenger",
		},
		&requestflag.InnerFlag[any]{
			Name:       "transcription.fallback-models",
			Usage:      "Up to 3 streaming models that take over transcription, in this order, when the model in use fails, at the start of a call or mid-call. `model` must be a streaming model too, and must support `language` alongside other models. On update, a list replaces the stored one: omit the field to keep the stored list, or send `null` or `[]` to remove it. When an update changes `model` or `language`, stored fallbacks that no longer fit are removed without an error. Can't be combined with `challenger`, the language booster; to replace a stored language booster, send `challenger: null` in the same request.",
			InnerField: "fallback_models",
		},
		&requestflag.InnerFlag[string]{
			Name:       "transcription.language",
			Usage:      "The language of the audio to be transcribed. If not set, or if set to `auto`, supported models will automatically detect the language. For `deepgram/flux`, supported values are: `auto` (Telnyx language detection controls the language hint), `multi` (no language hint), and language-specific hints `en`, `es`, `fr`, `de`, `hi`, `ru`, `pt`, `ja`, `it`, and `nl`. For `soniox/stt-rt-v4`, `soniox/stt-rt-v5`, and `soniox/stt-rt-v6`, `auto` omits the language hint and lets Soniox auto-detect; ISO 639-1 codes (e.g. `en`, `es`) bias detection toward that language; `settings.language_hints` can pin multiple languages at once instead. For `humain/realtime`, supported values are `ar`, `en`, `codeswitch` (Arabic/English code-switching), and `auto` (resolves server-side to code-switching). Unlike other models, `humain/realtime` does not fall back to `auto` when `language` is omitted — omitting it applies `en` instead. For `reson8/turns`, supported values are `auto` (or unset) for automatic language detection, and the language codes `nl`, `en`, `fr`, `fy`, `de`, `it`, `pl`, `pt`, `es`, and `sv` to fix the transcription language. For `cohere/ar-stt`, supported values are `ar` and `en`; unlike other models, this model does not auto-detect and defaults to `ar` when `language` is omitted. For `speechmatics/linden-1`, there is no auto-detect; set a code from Speechmatics' Realtime language list (67 language codes, including `es-bilingual-en` for Spanish and English bilingual, and the spelling and script variants `en-US`, `en-GB`, `en-AU`, `cmn-Hans`, and `cmn-Hant`; `en` alone uses the default spelling); unset defaults to `en`, while an explicit `auto`, `auto_beta`, or `multi` is rejected with a 400. For `fish/transcribe-stream-2`, supported values are `auto` (the default) and `ar`, `cs`, `da`, `de`, `el`, `en`, `es`, `fa`, `fi`, `fr`, `hi`, `hu`, `id`, `it`, `ja`, `ko`, `mk`, `ms`, `nl`, `pl`, `pt`, `ro`, `ru`, `sv`, `th`, `tl`, `tr`, `vi`, `zh`; Fish Audio detects the language of each turn, so a code is validated but does not change recognition.",
			InnerField: "language",
		},
		&requestflag.InnerFlag[string]{
			Name:       "transcription.model",
			Usage:      "The speech to text model to be used by the voice assistant. All Deepgram models are run on-premise.\n\n- `deepgram/flux` is optimized for turn-taking with multilingual language hints.\n- `deepgram/nova-3` is multilingual with automatic language detection.\n- `deepgram/nova-2` is Deepgram's previous-generation multilingual model.\n- `speechmatics/standard` is a Speechmatics model self-hosted by Telnyx; it supports a fixed set of language packs (including bilingual packs such as `ar_en`) and defaults to `en`.\n- `speechmatics/linden-1` (preview) is a vendor-hosted streaming model with no auto-detect; set `language` from Speechmatics' Realtime language list (defaults to `en`).\n- `azure/fast` is a multilingual Azure transcription model.\n- `assemblyai/stt-3-7-realtime-agent` (AssemblyAI STT-3.7 Realtime Agent) is a multilingual streaming model with configurable turn detection. The legacy aliases `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and `assemblyai/universal-streaming` are still accepted and run the same model.\n- `xai/grok-stt` is a multilingual Grok STT model.\n- `soniox/stt-rt-v4`, `soniox/stt-rt-v5`, and `soniox/stt-rt-v6` are multilingual streaming models with automatic language detection, configurable endpointing, term biasing (`context`), and `language_hints`.\n- `nvidia/parakeet-v3` is a multilingual transcription model with automatic language detection.\n- `omi-health/omi-med-stt-v1` is an English-only medical transcription model (Parakeet-based).\n- `humain/realtime` is a streaming model with native Arabic and Arabic/English code-switching support.\n- `reson8/turns` is a turn-based streaming model covering 10 European languages with automatic language detection.\n- `fish/transcribe-stream-2` is a vendor-hosted turn-based streaming model that detects the language of each turn across 29 languages.\n- `cohere/ar-stt` is a non-streaming Arabic and English transcription model.\n- `telnyx/basira` is a non-streaming Arabic transcription model.\n- Any other `model` is the name of a community STT engine published by another organization or registered by you (its default model is used), or `<engine>/<model>` for one of that engine's own models, called with your own key (`api_key_ref`, required). See [Community STT engines](/docs/voice/stt/community-engines) and the [Community STT Engines API](/api-reference/community-stt-engines/register-a-community-stt-engine).",
			InnerField: "model",
		},
		&requestflag.InnerFlag[string]{
			Name:       "transcription.region",
			Usage:      "Region on third party cloud providers (currently Azure) if using one of their models. Some regions require `api_key_ref`.",
			InnerField: "region",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "transcription.settings",
			InnerField: "settings",
		},
	},
	"voice-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "voice-settings.voice",
			Usage:      "The voice to be used by the voice assistant. Check the full list of [available voices](https://developers.telnyx.com/docs/voice/tts/available-voices) via our voices API.\nTo use ElevenLabs, you must reference your ElevenLabs API key as an integration secret under the `api_key_ref` field. See [integration secrets documentation](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret) for details. For Telnyx voices, use `Telnyx.<model_id>.<voice_id>` (e.g. Telnyx.KokoroTTS.af_heart). For Soniox voices, use `Soniox.tts-rt-v2.<voice_id>` (e.g. Soniox.tts-rt-v2.Emma); every Soniox voice speaks all supported languages. For ElevenLabs voices, use `ElevenLabs.<model_id>.<voice_id>` (e.g. `ElevenLabs.eleven_flash_v2_5.cgSgspJ2msm6clMCkdW9`), with the `ElevenLabs` prefix written exactly as shown. The voice must exist in the ElevenLabs account behind `api_key_ref`, and `<model_id>` must be a model that voice supports: list the exact identifiers with the [Voices API](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices) by passing `provider=elevenlabs` and your ElevenLabs API key. Voices that list no models, such as instant clones and designed voices, also accept `ElevenLabs.<voice_id>`, which uses ElevenLabs' default model. With `eleven_v3` and `eleven_v4` models only `temperature` is applied; `similarity_boost`, `style`, `use_speaker_boost` and `voice_speed` have no effect.\nThe voice portion of the identifier supports [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables) using mustache syntax (e.g. `Telnyx.Ultra.{{voice_id}}`). The variable is resolved at call time from your dynamic variables webhook, allowing you to select the voice dynamically per call.",
			InnerField: "voice",
		},
		&requestflag.InnerFlag[string]{
			Name:       "voice-settings.api-key-ref",
			Usage:      "The `identifier` for an integration secret [/v2/integration_secrets](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret) that refers to your ElevenLabs API key. Warning: Free plans are unlikely to work with this integration.",
			InnerField: "api_key_ref",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "voice-settings.background-audio",
			Usage:      "Optional background audio to play on the call. Use a predefined media bed, or supply a looped MP3 URL. If a media URL is chosen in the portal, customers can preview it before saving.",
			InnerField: "background_audio",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "voice-settings.expressive-mode",
			Usage:      "Enables emotionally expressive speech using SSML emotion tags. When enabled, the assistant uses audio tags like angry, excited, content, and sad to add emotional nuance. Only supported for Telnyx Ultra voices.",
			InnerField: "expressive_mode",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "voice-settings.language",
			Usage:      "Two-letter ISO 639-1 code of the language the voice synthesizes, for example `es`. Applies to Soniox and AssemblyAI voices, which speak every language of their model (AssemblyAI voices speak `en`, `es`, `de`, `fr`, `it`, `pt`). When unset, the voice synthesizes English.",
			InnerField: "language",
		},
		&requestflag.InnerFlag[string]{
			Name:       "voice-settings.language-boost",
			Usage:      "Language hint for speech synthesis. Default is null (no hint). Set to `auto` for automatic language detection. Used by Telnyx Ultra (`Telnyx.Ultra.*`), Telnyx Qwen3TTS (`Telnyx.Qwen3TTS.*`) and MiniMax (`Minimax.*`) voices. The accepted values depend on the voice, and a value the voice does not support is rejected with a `400`. Telnyx Ultra accepts every listed value except `Afrikaans`, `Catalan`, `Chinese,Yue`, `Filipino`, `Nynorsk`, `Persian` and `Slovenian`; `Georgian`, `Kannada`, `Malayalam` and `Tagalog` are accepted only for Telnyx Ultra. Telnyx Qwen3TTS accepts `auto`, `Chinese`, `English`, `French`, `German`, `Italian`, `Japanese`, `Korean`, `Portuguese`, `Russian` and `Spanish`. MiniMax accepts the plain language names except `Bengali`, `Georgian`, `Gujarati`, `Kannada`, `Malayalam`, `Marathi`, `Māori`, `Punjabi`, `Tagalog` and `Telugu`. For any other voice, the API accepts every plain language name except the four that are Telnyx Ultra only; whether the hint has an effect depends on the voice provider. The regional locales in this list are accepted only by Telnyx Ultra voices; other voices reject them with a `400`. Supports dynamic variable templates like `{{caller_language}}`, resolved from the assistant's dynamic variables at fetch time.\n\nOnly Telnyx Ultra voices additionally accept regional locales in `<base>-<REGION>` form (`es-MX`, `en-GB`, `pt-BR`, …) — the regional locales Cartesia's Sonic 3 synthesis supports, used to select an accent where the voice offers one. A regional value is matched case-insensitively and with underscores normalized (`ES-mx` and `es_mx` both save as `es-MX`); a value that is not a supported locale is rejected with a `400`. This list mirrors the accepted regional locales; the plain names above stay accepted.",
			InnerField: "language_boost",
		},
		&requestflag.InnerFlag[any]{
			Name:       "voice-settings.language-voices",
			Usage:      "Per-language voice settings for AI Assistants: when the caller's language is detected, the assistant switches to the matching entry for the rest of the call. Each entry is a voice settings object plus the two-letter ISO 639-1 `language` it applies to; fields the entry leaves unset are inherited from these voice settings, and a detected language with no entry keeps these voice settings. Set `language_voices` only on the assistant's `voice_settings`, not on a conversation-flow node. Voice switching runs only while the transcription language is `auto`, `auto_beta`, or `multi`, and only detections at or above the runtime confidence gate (default 0.7) switch the voice. Entries cannot use OpenAI Live, PersonaPlex, NemotronLabs VoiceChat, or Grok voices, and the same restriction applies to the assistant's own voice: setting `language_voices` is rejected when the assistant's voice is one of these. An entry's `language` must be a language its voice speaks, and for Soniox and AssemblyAI voices it is also the synthesis language. At most 10 entries.",
			InnerField: "language_voices",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "voice-settings.similarity-boost",
			Usage:      "Determines how closely the AI should adhere to the original voice when attempting to replicate it. Only applicable when using ElevenLabs.",
			InnerField: "similarity_boost",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "voice-settings.style",
			Usage:      "Determines the style exaggeration of the voice. Amplifies speaker style but consumes additional resources when set above 0. Only applicable when using ElevenLabs.",
			InnerField: "style",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "voice-settings.temperature",
			Usage:      "Determines how stable the voice is and the randomness between each generation. Lower values create a broader emotional range; higher values produce more consistent, monotonous output. Only applicable when using ElevenLabs, where it sets the voice's stability. When unset, the stability saved on the voice in your ElevenLabs account applies.",
			InnerField: "temperature",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "voice-settings.tool-call-audio",
			Usage:      "Optional sound played to the caller while the assistant runs a tool (for example a webhook or MCP tool). It replaces the background audio until the tool responds, then the background audio resumes. Defaults to null, which plays no sound; send `null` on update to clear it. Not played in conference calls.",
			InnerField: "tool_call_audio",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "voice-settings.use-speaker-boost",
			Usage:      "Amplifies similarity to the original speaker voice. Increases computational load and latency slightly. Only applicable when using ElevenLabs.",
			InnerField: "use_speaker_boost",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "voice-settings.voice-speed",
			Usage:      "The speed of the voice in the range [0.6, 1.5]. 1.0 is the default speed. Larger numbers make the voice faster, smaller numbers make it slower. Applies to Telnyx `Ultra` voices; values outside this range are rejected by the synthesis engine. Soniox voices support a speed range of 0.7 to 1.3. For ElevenLabs voices this sets the ElevenLabs speed, limited to 0.7 to 1.2: values outside that range are clamped to the nearest bound.",
			InnerField: "voice_speed",
		},
	},
	"websocket-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "websocket-settings.auth-ref",
			Usage:      "Integration secret identifier whose value Telnyx sends as an `Authorization: Bearer <value>` header on the upgrade request. Resolved on every connection attempt, so a rotated secret is picked up by the next reconnect.",
			InnerField: "auth_ref",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "websocket-settings.enabled",
			Usage:      "Whether Telnyx opens a WebSocket to `url` for each of this assistant's conversations. Defaults to `false`.",
			InnerField: "enabled",
		},
		&requestflag.InnerFlag[string]{
			Name:       "websocket-settings.url",
			Usage:      "The `ws://` or `wss://` endpoint Telnyx connects to. Required when `enabled` is `true`. Must be externally reachable — localhost, private IP ranges and `.local` domains are rejected.",
			InnerField: "url",
		},
	},
	"widget-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "widget-settings.agent-thinking-text",
			Usage:      "Text displayed while the agent is processing.",
			InnerField: "agent_thinking_text",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "widget-settings.audio-visualizer-config",
			InnerField: "audio_visualizer_config",
		},
		&requestflag.InnerFlag[string]{
			Name:       "widget-settings.default-state",
			Usage:      "The default state of the widget.",
			InnerField: "default_state",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "widget-settings.give-feedback-url",
			Usage:      "URL for users to give feedback.",
			InnerField: "give_feedback_url",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "widget-settings.logo-icon-url",
			Usage:      "URL to a custom logo icon for the widget.",
			InnerField: "logo_icon_url",
		},
		&requestflag.InnerFlag[string]{
			Name:       "widget-settings.position",
			Usage:      "The positioning style for the widget.",
			InnerField: "position",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "widget-settings.report-issue-url",
			Usage:      "URL for users to report issues.",
			InnerField: "report_issue_url",
		},
		&requestflag.InnerFlag[string]{
			Name:       "widget-settings.speak-to-interrupt-text",
			Usage:      "Text prompting users to speak to interrupt.",
			InnerField: "speak_to_interrupt_text",
		},
		&requestflag.InnerFlag[string]{
			Name:       "widget-settings.start-call-text",
			Usage:      "Custom text displayed on the start call button.",
			InnerField: "start_call_text",
		},
		&requestflag.InnerFlag[string]{
			Name:       "widget-settings.theme",
			Usage:      "The visual theme for the widget.",
			InnerField: "theme",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "widget-settings.view-history-url",
			Usage:      "URL to view conversation history.",
			InnerField: "view_history_url",
		},
	},
})

var aiAssistantsList = cli.Command{
	Name:            "list",
	Usage:           "Retrieve a list of all AI Assistants configured by the user.",
	Description:     "Retrieve a list of all AI Assistants configured by the user.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleAIAssistantsList,
	HideHelpCommand: true,
}

var aiAssistantsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Delete an AI Assistant by `assistant_id`.",
	Description: "Delete an AI Assistant by `assistant_id`.\n\nBy default this performs a soft delete: the assistant moves to the Recently\nDeleted list and stays restorable for 30 days, after which it is permanently\ndeleted automatically. The assistant's versions and TeXML application are\npreserved during the retention window.\n\nPass `hard_delete=true` to skip the retention window and permanently delete the\nassistant immediately. A hard delete erases the assistant and all of its\nversions, and deletes its TeXML application unless phone numbers are still\nassigned to it. It does not delete conversations, recordings, shared tools the\nassistant referenced, or knowledge-base embeddings.\n\nDeletion fails with `400` if other assistants reference this one through a\nhandoff tool or a conversation-flow edge — remove those references first.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "assistant-id",
			Required:  true,
			PathParam: "assistant_id",
		},
		&requestflag.Flag[bool]{
			Name:      "hard-delete",
			Usage:     "Permanently delete the assistant immediately instead of soft-deleting it to the Recently Deleted list, where it stays restorable for 30 days.",
			Default:   false,
			QueryPath: "hard_delete",
		},
	},
	Action:          handleAIAssistantsDelete,
	HideHelpCommand: true,
}

var aiAssistantsChat = cli.Command{
	Name:        "chat",
	Usage:       "This endpoint allows a client to send a chat message to a specific AI Assistant.\nThe assistant processes the message and returns a relevant reply based on the\ncurrent conversation context. Refer to the Conversation API to\n[create a conversation](https://developers.telnyx.com/api-reference/conversations/create-a-conversation),\n[filter existing conversations](https://developers.telnyx.com/api-reference/conversations/list-conversations),\n[fetch messages for a conversation](https://developers.telnyx.com/api-reference/conversations/get-conversation-messages),\nand\n[manually add messages to a conversation](https://developers.telnyx.com/api-reference/conversations/create-message).",
	Description: "This endpoint allows a client to send a chat message to a specific AI Assistant.\nThe assistant processes the message and returns a relevant reply based on the\ncurrent conversation context. Refer to the Conversation API to\n[create a conversation](https://developers.telnyx.com/api-reference/conversations/create-a-conversation),\n[filter existing conversations](https://developers.telnyx.com/api-reference/conversations/list-conversations),\n[fetch messages for a conversation](https://developers.telnyx.com/api-reference/conversations/get-conversation-messages),\nand\n[manually add messages to a conversation](https://developers.telnyx.com/api-reference/conversations/create-message).",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "assistant-id",
			Required:  true,
			PathParam: "assistant_id",
		},
		&requestflag.Flag[string]{
			Name:     "content",
			Usage:    "The message content sent by the client to the assistant",
			Required: true,
			BodyPath: "content",
		},
		&requestflag.Flag[string]{
			Name:     "conversation-id",
			Usage:    "A unique identifier for the conversation thread, used to maintain context",
			Required: true,
			BodyPath: "conversation_id",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "The optional display name of the user sending the message",
			BodyPath: "name",
		},
		&requestflag.Flag[bool]{
			Name:     "stream",
			Usage:    "When true, the response is streamed as Server-Sent Events (`text/event-stream`): `delta` events carry content fragments as they are generated, a final `done` event carries the full content plus `whatsapp_template`, and a terminal `error` event reports failures that happen after streaming started. When false (default), the response is a single JSON object.",
			Default:  false,
			BodyPath: "stream",
		},
	},
	Action:          handleAIAssistantsChat,
	HideHelpCommand: true,
}

var aiAssistantsClone = cli.Command{
	Name:        "clone",
	Usage:       "Clone an existing assistant, excluding telephony and messaging settings.",
	Description: "Clone an existing assistant, excluding telephony and messaging settings.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "assistant-id",
			Required:  true,
			PathParam: "assistant_id",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAIAssistantsClone,
	HideHelpCommand: true,
}

var aiAssistantsGetTexml = cli.Command{
	Name:        "get-texml",
	Usage:       "Get an assistant texml by `assistant_id`.",
	Description: "Get an assistant texml by `assistant_id`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "assistant-id",
			Required:  true,
			PathParam: "assistant_id",
		},
	},
	Action:          handleAIAssistantsGetTexml,
	HideHelpCommand: true,
}

var aiAssistantsImports = cli.Command{
	Name:        "imports",
	Usage:       "Import assistants from external providers. Any assistant that has already been\nimported will be overwritten with its latest version from the importing\nprovider.",
	Description: "Import assistants from external providers. Any assistant that has already been\nimported will be overwritten with its latest version from the importing\nprovider.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "api-key-ref",
			Usage:    "Integration secret pointer that refers to the API key for the external provider. This should be an identifier for an integration secret created via /v2/integration_secrets.",
			Required: true,
			BodyPath: "api_key_ref",
		},
		&requestflag.Flag[string]{
			Name:     "provider",
			Usage:    "The external provider to import assistants from.",
			Required: true,
			BodyPath: "provider",
		},
		&requestflag.Flag[[]string]{
			Name:     "import-id",
			Usage:    "Optional list of assistant IDs to import from the external provider. If not provided, all assistants will be imported.",
			BodyPath: "import_ids",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAIAssistantsImports,
	HideHelpCommand: true,
}

var aiAssistantsRestore = cli.Command{
	Name:        "restore",
	Usage:       "Restore a soft-deleted assistant from the Recently Deleted list.",
	Description: "Restore a soft-deleted assistant from the Recently Deleted list.\n\nThe assistant becomes fully active again with its versions and TeXML application\nas they were at deletion time. Restoring does not re-enable numbers or\nconnections that were released separately after the deletion.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "assistant-id",
			Required:  true,
			PathParam: "assistant_id",
		},
	},
	Action:          handleAIAssistantsRestore,
	HideHelpCommand: true,
}

var aiAssistantsSendSMS = cli.Command{
	Name:        "send-sms",
	Usage:       "Send an SMS message for an assistant. This endpoint:",
	Description: "Send an SMS message for an assistant. This endpoint:\n\n1. Validates the assistant exists and has messaging profile configured\n2. If should_create_conversation is true, creates a new conversation with\n   metadata\n3. Sends the SMS message (If `text` is set, this will be sent. Otherwise, if\n   this is the first message in the conversation and the assistant has a\n   `greeting` configured, this will be sent. Otherwise the assistant will\n   generate the text to send.)\n4. Updates conversation metadata if provided\n5. Returns the conversation ID",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "assistant-id",
			Required:  true,
			PathParam: "assistant_id",
		},
		&requestflag.Flag[string]{
			Name:     "from",
			Required: true,
			BodyPath: "from",
		},
		&requestflag.Flag[string]{
			Name:     "to",
			Required: true,
			BodyPath: "to",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "conversation-metadata",
			BodyPath: "conversation_metadata",
		},
		&requestflag.Flag[bool]{
			Name:     "should-create-conversation",
			BodyPath: "should_create_conversation",
		},
		&requestflag.Flag[string]{
			Name:     "text",
			BodyPath: "text",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAIAssistantsSendSMS,
	HideHelpCommand: true,
}

var aiAssistantsWhatsapp = cli.Command{
	Name:        "whatsapp",
	Usage:       "Start a WhatsApp conversation with a customer from the business side. This\nendpoint:",
	Description: "Start a WhatsApp conversation with a customer from the business side. This\nendpoint:\n\n1. Validates that `from` is a WhatsApp number on your account whose messaging\n   profile has this assistant configured\n2. Creates a new `whatsapp_chat` conversation with the provided metadata\n3. Asks the assistant to pick one of its approved WhatsApp templates and fill\n   its variables from `content`\n4. Sends the template from `from` to `to`\n5. Returns the conversation ID and the message ID\n\nWhen the customer replies, the reply is routed to the same conversation and the\nassistant answers within the 24-hour customer service window. The assistant\nneeds a `whatsapp_template` tool with at least one approved template, data\nretention enabled and PII redaction disabled.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "assistant-id",
			Required:  true,
			PathParam: "assistant_id",
		},
		&requestflag.Flag[string]{
			Name:     "content",
			Usage:    "Instruction for the assistant, including the values for the template variables, e.g. `Send the login verification code 482913 to the customer.`",
			Required: true,
			BodyPath: "content",
		},
		&requestflag.Flag[string]{
			Name:     "from",
			Usage:    "WhatsApp number on your account to send from, in E.164 format. Its messaging profile must have this assistant configured.",
			Required: true,
			BodyPath: "from",
		},
		&requestflag.Flag[string]{
			Name:     "to",
			Usage:    "Customer to message, as an E.164 phone number or a WhatsApp business-scoped user ID (BSUID).",
			Required: true,
			BodyPath: "to",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "conversation-metadata",
			Usage:    "Metadata stored on the conversation. Keys starting with `telnyx_` and the `assistant_id` key are reserved.",
			BodyPath: "conversation_metadata",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAIAssistantsWhatsapp,
	HideHelpCommand: true,
}

func handleAIAssistantsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIAssistantNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Assistants.New(ctx, params, options...)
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
		Title:          "ai:assistants create",
		Transform:      transform,
	})
}

func handleAIAssistantsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("assistant-id") && len(unusedArgs) > 0 {
		cmd.Set("assistant-id", unusedArgs[0])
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

	params := telnyx.AIAssistantGetParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Assistants.Get(
		ctx,
		cmd.Value("assistant-id").(string),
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
		Title:          "ai:assistants retrieve",
		Transform:      transform,
	})
}

func handleAIAssistantsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("assistant-id") && len(unusedArgs) > 0 {
		cmd.Set("assistant-id", unusedArgs[0])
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

	params := telnyx.AIAssistantUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Assistants.Update(
		ctx,
		cmd.Value("assistant-id").(string),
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
		Title:          "ai:assistants update",
		Transform:      transform,
	})
}

func handleAIAssistantsList(ctx context.Context, cmd *cli.Command) error {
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

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Assistants.List(ctx, options...)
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
		Title:          "ai:assistants list",
		Transform:      transform,
	})
}

func handleAIAssistantsDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("assistant-id") && len(unusedArgs) > 0 {
		cmd.Set("assistant-id", unusedArgs[0])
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

	params := telnyx.AIAssistantDeleteParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Assistants.Delete(
		ctx,
		cmd.Value("assistant-id").(string),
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
		Title:          "ai:assistants delete",
		Transform:      transform,
	})
}

func handleAIAssistantsChat(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("assistant-id") && len(unusedArgs) > 0 {
		cmd.Set("assistant-id", unusedArgs[0])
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

	params := telnyx.AIAssistantChatParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Assistants.Chat(
		ctx,
		cmd.Value("assistant-id").(string),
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
		Title:          "ai:assistants chat",
		Transform:      transform,
	})
}

func handleAIAssistantsClone(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("assistant-id") && len(unusedArgs) > 0 {
		cmd.Set("assistant-id", unusedArgs[0])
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

	params := telnyx.AIAssistantCloneParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Assistants.Clone(
		ctx,
		cmd.Value("assistant-id").(string),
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
		Title:          "ai:assistants clone",
		Transform:      transform,
	})
}

func handleAIAssistantsGetTexml(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("assistant-id") && len(unusedArgs) > 0 {
		cmd.Set("assistant-id", unusedArgs[0])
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
	_, err = client.AI.Assistants.GetTexml(ctx, cmd.Value("assistant-id").(string), options...)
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
		Title:          "ai:assistants get-texml",
		Transform:      transform,
	})
}

func handleAIAssistantsImports(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIAssistantImportsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Assistants.Imports(ctx, params, options...)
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
		Title:          "ai:assistants imports",
		Transform:      transform,
	})
}

func handleAIAssistantsRestore(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("assistant-id") && len(unusedArgs) > 0 {
		cmd.Set("assistant-id", unusedArgs[0])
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
	_, err = client.AI.Assistants.Restore(ctx, cmd.Value("assistant-id").(string), options...)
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
		Title:          "ai:assistants restore",
		Transform:      transform,
	})
}

func handleAIAssistantsSendSMS(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("assistant-id") && len(unusedArgs) > 0 {
		cmd.Set("assistant-id", unusedArgs[0])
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

	params := telnyx.AIAssistantSendSMSParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Assistants.SendSMS(
		ctx,
		cmd.Value("assistant-id").(string),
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
		Title:          "ai:assistants send-sms",
		Transform:      transform,
	})
}

func handleAIAssistantsWhatsapp(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("assistant-id") && len(unusedArgs) > 0 {
		cmd.Set("assistant-id", unusedArgs[0])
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

	params := telnyx.AIAssistantWhatsappParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Assistants.Whatsapp(
		ctx,
		cmd.Value("assistant-id").(string),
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
		Title:          "ai:assistants whatsapp",
		Transform:      transform,
	})
}
