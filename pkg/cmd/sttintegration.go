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

var sttIntegrationsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Register a WebSocket speech-to-text engine. The engine starts at `status: draft`\nand cannot serve other organizations' traffic until an admin approves it (your\nown organization can try it with its own key meanwhile). It is\n`visibility: private` unless you set `public`: a private engine can be used only\nby your organization, a public one by any organization once it is `active`. See\nthe [Community STT engines guide](/docs/voice/stt/community-engines) for the\nfull review flow.",
	Description: "Register a WebSocket speech-to-text engine. The engine starts at `status: draft`\nand cannot serve other organizations' traffic until an admin approves it (your\nown organization can try it with its own key meanwhile). It is\n`visibility: private` unless you set `public`: a private engine can be used only\nby your organization, a public one by any organization once it is `active`. See\nthe [Community STT engines guide](/docs/voice/stt/community-engines) for the\nfull review flow.\n\n`websocket_url` must be `wss://` with a real host; a plain `ws://` URL is\nrejected, and so is a credential embedded in it. Callers bring their own key for\nyour engine: Telnyx stores none, so there is nothing to register here. The\nengine needs at least one `models` entry.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]map[string]any]{
			Name:     "model",
			Usage:    "The models your engine offers, each with the languages it supports. A caller selects one by sending its `name` as `model` next to the engine's name; your engine receives it as the `model` connect parameter. At least one, up to 20; each `name` is 1-32 characters: lowercase letters, digits, hyphens, underscores and dots, starting with a letter or digit. A model's `supported_languages` is its own list: a model that lists none accepts any language. Models and their languages are reviewed with the engine: changing them requires re-approval. Sending `models` replaces the whole list.",
			Required: true,
			BodyPath: "models",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "The engine's unique name, and how you select it: send it as the engine (the start of `model` on an assistant, `<name>` or `<name>/<model>`; `transcription_engine` on Call Control and WebSocket streaming; `transcriptionEngine` in TeXML) together with your own key (`api_key_ref`). 1-64 characters: lowercase letters, digits, hyphens and underscores, starting with a letter or digit. Vendor names (`deepgram`, `azure`, `telnyx`, `google`, `xai`, `assemblyai`, `speechmatics`, `soniox`, `parakeet`, `nvidia`, `omi-health`, `humain`, `reson8`, `cohere`, `fish`, `fishaudio`, `fish-audio`, `openai`, `distil-whisper`, and the spellings `omi_health`, `distil_whisper`, `fish_audio`, `deepgram-flux` and `deepgram_flux`), Deepgram's models written without the vendor (`flux`, `flux-multi`, `nova-2`, `nova-3` and `nova-3-medical`), the legacy engine codes `a` and `b`, and `custom` are reserved. Unique across all Telnyx accounts and cannot be changed after creation.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[string]{
			Name:     "websocket-url",
			Usage:    "The engine's WebSocket endpoint. Must be a `wss://` URL with a host on the public internet: plaintext `ws://`, private, loopback, link-local, shared (carrier-grade NAT), benchmarking, documentation, multicast and reserved addresses, numeric spellings of an address other than the plain dotted form, and internal hostnames (single-label names and names ending in `.local`, `.internal`, `.consul`, `.svc` or `.telnyx.io`, for example) are rejected. Do not embed credentials in the URL: a query parameter whose name looks like a credential (it contains `token`, `key`, `secret`, `password`, `pwd`, `auth`, `credential` or `bearer`) is rejected, and callers send their own key.",
			Required: true,
			BodyPath: "websocket_url",
		},
		&requestflag.Flag[int64]{
			Name:     "connect-timeout-ms",
			Usage:    "How long a caller waits for your engine's WebSocket handshake before giving up.",
			Default:  3000,
			BodyPath: "connect_timeout_ms",
		},
		&requestflag.Flag[string]{
			Name:     "contact-email",
			Usage:    "Not shown on `GET /stt_integrations/discoverable`; visible only on your own engine record.",
			BodyPath: "contact_email",
		},
		&requestflag.Flag[string]{
			Name:     "data-retention-policy-url",
			BodyPath: "data_retention_policy_url",
		},
		&requestflag.Flag[*string]{
			Name:     "default-model",
			Usage:    "The model used when a call names none. Must be the `name` of one of `models`. Required when the engine has more than one model; with a single model it is that model and may be omitted.",
			BodyPath: "default_model",
		},
		&requestflag.Flag[string]{
			Name:     "documentation-url",
			Usage:    "An `https://` page where callers learn how to get a key for your engine and how to use it, with a host and no credentials in it, at most 2048 characters. Shown in `GET /stt_integrations/discoverable`.",
			BodyPath: "documentation_url",
		},
		&requestflag.Flag[string]{
			Name:     "fallback-engine",
			Usage:    "Stored for your own reference only — not currently read by any caller, so setting it has no effect on call behavior yet.",
			BodyPath: "fallback_engine",
		},
		&requestflag.Flag[[]string]{
			Name:     "supported-encoding",
			Usage:    "Audio formats your engine accepts: any of `linear16`, `linear32`, `mulaw`, `alaw`, `opus`, `amr_nb` and `speex`. It must include `linear32`, the format calls and AI Assistants send. Declaring none (or an empty list) means your engine receives `linear16`, `linear32`, `mulaw` or `alaw`; to receive `opus`, `amr_nb` or `speex`, list them.",
			BodyPath: "supported_encodings",
		},
		&requestflag.Flag[[]int64]{
			Name:     "supported-sample-rate",
			Usage:    "Audio sample rates (Hz) your engine accepts, from 1 to 48000. It must include `16000`, the rate calls and AI Assistants send. Declaring none (or an empty list) means your engine receives 8000 or 16000 Hz audio; to receive any other rate, list it.",
			BodyPath: "supported_sample_rates",
		},
		&requestflag.Flag[string]{
			Name:     "visibility",
			Usage:    "`private`: listed only for the owning organization, and usable only by it while `status` is `draft` or `active`. `public`: once `status` is `active`, listed for every organization via `GET /stt_integrations/discoverable` and usable by any organization, by the engine's `name`. A public engine that is not `active` (`draft`, `disabled` or `suspended`) is not usable by other organizations.",
			BodyPath: "visibility",
		},
	},
	Action:          handleSttIntegrationsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"model": {
		&requestflag.InnerFlag[string]{
			Name:       "model.name",
			Usage:      "The model's name, sent by callers as `model` and to your engine as the `model` connect parameter. 1-32 characters: lowercase letters, digits, hyphens, underscores and dots, starting with a letter or digit.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "model.supported-languages",
			Usage:      "The languages this model supports. Omit or leave empty for no restriction. A model's languages are its own.",
			InnerField: "supported_languages",
		},
	},
})

var sttIntegrationsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Retrieve one of your own community STT engines by ID.",
	Description: "Retrieve one of your own community STT engines by ID.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleSttIntegrationsRetrieve,
	HideHelpCommand: true,
}

var sttIntegrationsUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:        "update",
	Usage:       "Update one of your own community STT engines. `PATCH` behaves the same as `PUT`:\nonly the fields you send are changed. `name` cannot be changed after creation:\nit may be sent only if it equals the engine's current name, otherwise the\nrequest is rejected with a `422`. Changing `websocket_url`, any `supported_*`\nfield, `models` (including any model's `supported_languages`), `default_model`,\nor narrowing-to-public `visibility` invalidates an existing approval — the\nengine returns to `review_status: null` and must be re-reviewed, since what was\napproved is no longer what's being served.",
	Description: "Update one of your own community STT engines. `PATCH` behaves the same as `PUT`:\nonly the fields you send are changed. `name` cannot be changed after creation:\nit may be sent only if it equals the engine's current name, otherwise the\nrequest is rejected with a `422`. Changing `websocket_url`, any `supported_*`\nfield, `models` (including any model's `supported_languages`), `default_model`,\nor narrowing-to-public `visibility` invalidates an existing approval — the\nengine returns to `review_status: null` and must be re-reviewed, since what was\napproved is no longer what's being served.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[int64]{
			Name:     "connect-timeout-ms",
			BodyPath: "connect_timeout_ms",
		},
		&requestflag.Flag[*string]{
			Name:     "contact-email",
			Usage:    "Send `null` to clear it; omit the field to leave it unchanged.",
			BodyPath: "contact_email",
		},
		&requestflag.Flag[*string]{
			Name:     "data-retention-policy-url",
			Usage:    "Send `null` to clear it; omit the field to leave it unchanged.",
			BodyPath: "data_retention_policy_url",
		},
		&requestflag.Flag[string]{
			Name:     "default-model",
			Usage:    "The model used when a call names none. Must be the `name` of one of `models`. Required when the engine has more than one model; with a single model it is that model and may be omitted.",
			BodyPath: "default_model",
		},
		&requestflag.Flag[*string]{
			Name:     "documentation-url",
			Usage:    "An `https://` page where callers learn how to get a key for your engine and how to use it, with a host and no credentials in it, at most 2048 characters. Send `null` to clear it; omit the field to leave it unchanged.",
			BodyPath: "documentation_url",
		},
		&requestflag.Flag[*string]{
			Name:     "fallback-engine",
			Usage:    "Send `null` to clear it; omit the field to leave it unchanged.",
			BodyPath: "fallback_engine",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "model",
			Usage:    "The models your engine offers, each with the languages it supports. A caller selects one by sending its `name` as `model` next to the engine's name; your engine receives it as the `model` connect parameter. At least one, up to 20; each `name` is 1-32 characters: lowercase letters, digits, hyphens, underscores and dots, starting with a letter or digit. A model's `supported_languages` is its own list: a model that lists none accepts any language. Models and their languages are reviewed with the engine: changing them requires re-approval. Sending `models` replaces the whole list.",
			BodyPath: "models",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "The engine's unique name, and how you select it: send it as the engine (the start of `model` on an assistant, `<name>` or `<name>/<model>`; `transcription_engine` on Call Control and WebSocket streaming; `transcriptionEngine` in TeXML) together with your own key (`api_key_ref`). 1-64 characters: lowercase letters, digits, hyphens and underscores, starting with a letter or digit. Vendor names (`deepgram`, `azure`, `telnyx`, `google`, `xai`, `assemblyai`, `speechmatics`, `soniox`, `parakeet`, `nvidia`, `omi-health`, `humain`, `reson8`, `cohere`, `fish`, `fishaudio`, `fish-audio`, `openai`, `distil-whisper`, and the spellings `omi_health`, `distil_whisper`, `fish_audio`, `deepgram-flux` and `deepgram_flux`), Deepgram's models written without the vendor (`flux`, `flux-multi`, `nova-2`, `nova-3` and `nova-3-medical`), the legacy engine codes `a` and `b`, and `custom` are reserved. Unique across all Telnyx accounts and cannot be changed after creation.",
			BodyPath: "name",
		},
		&requestflag.Flag[[]string]{
			Name:     "supported-encoding",
			Usage:    "Audio formats your engine accepts: any of `linear16`, `linear32`, `mulaw`, `alaw`, `opus`, `amr_nb` and `speex`. It must include `linear32`, the format calls and AI Assistants send. Declaring none (or an empty list) means your engine receives `linear16`, `linear32`, `mulaw` or `alaw`; to receive `opus`, `amr_nb` or `speex`, list them.",
			BodyPath: "supported_encodings",
		},
		&requestflag.Flag[[]int64]{
			Name:     "supported-sample-rate",
			Usage:    "Audio sample rates (Hz) your engine accepts, from 1 to 48000. It must include `16000`, the rate calls and AI Assistants send. Declaring none (or an empty list) means your engine receives 8000 or 16000 Hz audio; to receive any other rate, list it.",
			BodyPath: "supported_sample_rates",
		},
		&requestflag.Flag[string]{
			Name:     "visibility",
			Usage:    "`private`: listed only for the owning organization, and usable only by it while `status` is `draft` or `active`. `public`: once `status` is `active`, listed for every organization via `GET /stt_integrations/discoverable` and usable by any organization, by the engine's `name`. A public engine that is not `active` (`draft`, `disabled` or `suspended`) is not usable by other organizations.",
			BodyPath: "visibility",
		},
		&requestflag.Flag[string]{
			Name:     "websocket-url",
			Usage:    "Must be a `wss://` URL with a host on the public internet; the same rules as when registering.",
			BodyPath: "websocket_url",
		},
	},
	Action:          handleSttIntegrationsUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"model": {
		&requestflag.InnerFlag[string]{
			Name:       "model.name",
			Usage:      "The model's name, sent by callers as `model` and to your engine as the `model` connect parameter. 1-32 characters: lowercase letters, digits, hyphens, underscores and dots, starting with a letter or digit.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "model.supported-languages",
			Usage:      "The languages this model supports. Omit or leave empty for no restriction. A model's languages are its own.",
			InnerField: "supported_languages",
		},
	},
})

var sttIntegrationsList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "List every community STT engine your organization has registered, at any status\nor visibility. Use `GET /stt_integrations/discoverable` instead to also see\nother organizations' public, active engines.",
	Description: "List every community STT engine your organization has registered, at any status\nor visibility. Use `GET /stt_integrations/discoverable` instead to also see\nother organizations' public, active engines.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "page",
			Usage:     "Consolidated page parameter (deepObject style). Originally: page[size], page[number]",
			QueryPath: "page",
		},
		&requestflag.Flag[string]{
			Name:      "status",
			Usage:     "Whether the engine can serve traffic right now — independent of `visibility` and `review_status`. `draft`: not yet approved (new and awaiting its first review, rejected and awaiting a fix, or approved earlier and awaiting re-review after a review-sensitive change). `active`: serving traffic. `disabled`: owner-paused, reversible via `enable`. `suspended`: Telnyx-paused (an SLA or abuse action) — the owner cannot clear this by calling `enable`; Telnyx can reinstate it.",
			QueryPath: "status",
		},
		&requestflag.Flag[string]{
			Name:      "visibility",
			Usage:     "`private`: listed only for the owning organization, and usable only by it while `status` is `draft` or `active`. `public`: once `status` is `active`, listed for every organization via `GET /stt_integrations/discoverable` and usable by any organization, by the engine's `name`. A public engine that is not `active` (`draft`, `disabled` or `suspended`) is not usable by other organizations.",
			QueryPath: "visibility",
		},
	},
	Action:          handleSttIntegrationsList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"page": {
		&requestflag.InnerFlag[int64]{
			Name:       "page.number",
			InnerField: "number",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "page.size",
			Usage:      "Clamped to 1-100.",
			InnerField: "size",
		},
	},
})

var sttIntegrationsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Delete one of your own community STT engines. The engine disappears from every\nlisting and lookup and can no longer serve traffic, but its `name` stays\nreserved for your organization: no other organization can register it, and you\ncan register it again later. An assistant or call still configured with that\nengine name cannot use it until an engine with that name exists again.",
	Description: "Delete one of your own community STT engines. The engine disappears from every\nlisting and lookup and can no longer serve traffic, but its `name` stays\nreserved for your organization: no other organization can register it, and you\ncan register it again later. An assistant or call still configured with that\nengine name cannot use it until an engine with that name exists again.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleSttIntegrationsDelete,
	HideHelpCommand: true,
}

var sttIntegrationsDisable = cli.Command{
	Name:        "disable",
	Usage:       "Pause an `active` engine so it stops serving traffic, without deleting it.\nOwner-initiated and owner-reversible via `enable`. Only an `active` engine can\nbe disabled. While an engine is disabled, no organization can use it, including\nother organizations if it is `public`.",
	Description: "Pause an `active` engine so it stops serving traffic, without deleting it.\nOwner-initiated and owner-reversible via `enable`. Only an `active` engine can\nbe disabled. While an engine is disabled, no organization can use it, including\nother organizations if it is `public`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleSttIntegrationsDisable,
	HideHelpCommand: true,
}

var sttIntegrationsEnable = cli.Command{
	Name:        "enable",
	Usage:       "Resume a `disabled` engine. Only a `disabled` engine can be enabled — this\ncannot clear a Telnyx-initiated `suspended` status (an SLA or abuse action).\nContact support if your engine is suspended.",
	Description: "Resume a `disabled` engine. Only a `disabled` engine can be enabled — this\ncannot clear a Telnyx-initiated `suspended` status (an SLA or abuse action).\nContact support if your engine is suspended.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleSttIntegrationsEnable,
	HideHelpCommand: true,
}

var sttIntegrationsReplace = requestflag.WithInnerFlags(cli.Command{
	Name:        "replace",
	Usage:       "Update one of your own community STT engines. Only the fields you send are\nchanged. `name` cannot be changed after creation: it may be sent only if it\nequals the engine's current name, otherwise the request is rejected with a\n`422`. Changing `websocket_url`, any `supported_*` field, `models` (including\nany model's `supported_languages`), `default_model`, or narrowing-to-public\n`visibility` invalidates an existing approval — the engine returns to\n`review_status: null` and must be re-reviewed, since what was approved is no\nlonger what's being served.",
	Description: "Update one of your own community STT engines. Only the fields you send are\nchanged. `name` cannot be changed after creation: it may be sent only if it\nequals the engine's current name, otherwise the request is rejected with a\n`422`. Changing `websocket_url`, any `supported_*` field, `models` (including\nany model's `supported_languages`), `default_model`, or narrowing-to-public\n`visibility` invalidates an existing approval — the engine returns to\n`review_status: null` and must be re-reviewed, since what was approved is no\nlonger what's being served.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[int64]{
			Name:     "connect-timeout-ms",
			BodyPath: "connect_timeout_ms",
		},
		&requestflag.Flag[*string]{
			Name:     "contact-email",
			Usage:    "Send `null` to clear it; omit the field to leave it unchanged.",
			BodyPath: "contact_email",
		},
		&requestflag.Flag[*string]{
			Name:     "data-retention-policy-url",
			Usage:    "Send `null` to clear it; omit the field to leave it unchanged.",
			BodyPath: "data_retention_policy_url",
		},
		&requestflag.Flag[string]{
			Name:     "default-model",
			Usage:    "The model used when a call names none. Must be the `name` of one of `models`. Required when the engine has more than one model; with a single model it is that model and may be omitted.",
			BodyPath: "default_model",
		},
		&requestflag.Flag[*string]{
			Name:     "documentation-url",
			Usage:    "An `https://` page where callers learn how to get a key for your engine and how to use it, with a host and no credentials in it, at most 2048 characters. Send `null` to clear it; omit the field to leave it unchanged.",
			BodyPath: "documentation_url",
		},
		&requestflag.Flag[*string]{
			Name:     "fallback-engine",
			Usage:    "Send `null` to clear it; omit the field to leave it unchanged.",
			BodyPath: "fallback_engine",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "model",
			Usage:    "The models your engine offers, each with the languages it supports. A caller selects one by sending its `name` as `model` next to the engine's name; your engine receives it as the `model` connect parameter. At least one, up to 20; each `name` is 1-32 characters: lowercase letters, digits, hyphens, underscores and dots, starting with a letter or digit. A model's `supported_languages` is its own list: a model that lists none accepts any language. Models and their languages are reviewed with the engine: changing them requires re-approval. Sending `models` replaces the whole list.",
			BodyPath: "models",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "The engine's unique name, and how you select it: send it as the engine (the start of `model` on an assistant, `<name>` or `<name>/<model>`; `transcription_engine` on Call Control and WebSocket streaming; `transcriptionEngine` in TeXML) together with your own key (`api_key_ref`). 1-64 characters: lowercase letters, digits, hyphens and underscores, starting with a letter or digit. Vendor names (`deepgram`, `azure`, `telnyx`, `google`, `xai`, `assemblyai`, `speechmatics`, `soniox`, `parakeet`, `nvidia`, `omi-health`, `humain`, `reson8`, `cohere`, `fish`, `fishaudio`, `fish-audio`, `openai`, `distil-whisper`, and the spellings `omi_health`, `distil_whisper`, `fish_audio`, `deepgram-flux` and `deepgram_flux`), Deepgram's models written without the vendor (`flux`, `flux-multi`, `nova-2`, `nova-3` and `nova-3-medical`), the legacy engine codes `a` and `b`, and `custom` are reserved. Unique across all Telnyx accounts and cannot be changed after creation.",
			BodyPath: "name",
		},
		&requestflag.Flag[[]string]{
			Name:     "supported-encoding",
			Usage:    "Audio formats your engine accepts: any of `linear16`, `linear32`, `mulaw`, `alaw`, `opus`, `amr_nb` and `speex`. It must include `linear32`, the format calls and AI Assistants send. Declaring none (or an empty list) means your engine receives `linear16`, `linear32`, `mulaw` or `alaw`; to receive `opus`, `amr_nb` or `speex`, list them.",
			BodyPath: "supported_encodings",
		},
		&requestflag.Flag[[]int64]{
			Name:     "supported-sample-rate",
			Usage:    "Audio sample rates (Hz) your engine accepts, from 1 to 48000. It must include `16000`, the rate calls and AI Assistants send. Declaring none (or an empty list) means your engine receives 8000 or 16000 Hz audio; to receive any other rate, list it.",
			BodyPath: "supported_sample_rates",
		},
		&requestflag.Flag[string]{
			Name:     "visibility",
			Usage:    "`private`: listed only for the owning organization, and usable only by it while `status` is `draft` or `active`. `public`: once `status` is `active`, listed for every organization via `GET /stt_integrations/discoverable` and usable by any organization, by the engine's `name`. A public engine that is not `active` (`draft`, `disabled` or `suspended`) is not usable by other organizations.",
			BodyPath: "visibility",
		},
		&requestflag.Flag[string]{
			Name:     "websocket-url",
			Usage:    "Must be a `wss://` URL with a host on the public internet; the same rules as when registering.",
			BodyPath: "websocket_url",
		},
	},
	Action:          handleSttIntegrationsReplace,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"model": {
		&requestflag.InnerFlag[string]{
			Name:       "model.name",
			Usage:      "The model's name, sent by callers as `model` and to your engine as the `model` connect parameter. 1-32 characters: lowercase letters, digits, hyphens, underscores and dots, starting with a letter or digit.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "model.supported-languages",
			Usage:      "The languages this model supports. Omit or leave empty for no restriction. A model's languages are its own.",
			InnerField: "supported_languages",
		},
	},
})

var sttIntegrationsRetrieveDiscoverable = requestflag.WithInnerFlags(cli.Command{
	Name:        "retrieve-discoverable",
	Usage:       "List every engine you own (any status or visibility), plus every other\norganization's engine that is `visibility: public` and `status: active`. Each\nentry is redacted to the fields needed to reference the engine — no owner\nidentifiers, contact details or review-workflow detail, even for your own rows.\nA row with `status: active` can be used: set `transcription.model` to the row's\n`name`, or to `<name>/<model>` for one of its models, and\n`transcription.api_key_ref` to your own key for the engine (see its\n`documentation_url`). Your own `draft` engine can be tried by your organization\nonly; your `disabled` and `suspended` engines are listed too, but cannot serve\ntraffic. Using another organization's engine sends your callers' audio to the\npublisher's server, so check its `data_retention_policy_url` first. The\npublisher can withdraw a public engine at any time (by making it private,\ndisabling or deleting it), after which calls that name it stop transcribing with\nit.",
	Description: "List every engine you own (any status or visibility), plus every other\norganization's engine that is `visibility: public` and `status: active`. Each\nentry is redacted to the fields needed to reference the engine — no owner\nidentifiers, contact details or review-workflow detail, even for your own rows.\nA row with `status: active` can be used: set `transcription.model` to the row's\n`name`, or to `<name>/<model>` for one of its models, and\n`transcription.api_key_ref` to your own key for the engine (see its\n`documentation_url`). Your own `draft` engine can be tried by your organization\nonly; your `disabled` and `suspended` engines are listed too, but cannot serve\ntraffic. Using another organization's engine sends your callers' audio to the\npublisher's server, so check its `data_retention_policy_url` first. The\npublisher can withdraw a public engine at any time (by making it private,\ndisabling or deleting it), after which calls that name it stop transcribing with\nit.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "page",
			Usage:     "Consolidated page parameter (deepObject style). Originally: page[size], page[number]",
			QueryPath: "page",
		},
		&requestflag.Flag[string]{
			Name:      "status",
			Usage:     "Whether the engine can serve traffic right now — independent of `visibility` and `review_status`. `draft`: not yet approved (new and awaiting its first review, rejected and awaiting a fix, or approved earlier and awaiting re-review after a review-sensitive change). `active`: serving traffic. `disabled`: owner-paused, reversible via `enable`. `suspended`: Telnyx-paused (an SLA or abuse action) — the owner cannot clear this by calling `enable`; Telnyx can reinstate it.",
			QueryPath: "status",
		},
		&requestflag.Flag[string]{
			Name:      "visibility",
			Usage:     "`private`: listed only for the owning organization, and usable only by it while `status` is `draft` or `active`. `public`: once `status` is `active`, listed for every organization via `GET /stt_integrations/discoverable` and usable by any organization, by the engine's `name`. A public engine that is not `active` (`draft`, `disabled` or `suspended`) is not usable by other organizations.",
			QueryPath: "visibility",
		},
	},
	Action:          handleSttIntegrationsRetrieveDiscoverable,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"page": {
		&requestflag.InnerFlag[int64]{
			Name:       "page.number",
			InnerField: "number",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "page.size",
			Usage:      "Clamped to 1-100.",
			InnerField: "size",
		},
	},
})

func handleSttIntegrationsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SttIntegrationNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SttIntegrations.New(ctx, params, options...)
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
		Title:          "stt-integrations create",
		Transform:      transform,
	})
}

func handleSttIntegrationsRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.SttIntegrations.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "stt-integrations retrieve",
		Transform:      transform,
	})
}

func handleSttIntegrationsUpdate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SttIntegrationUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SttIntegrations.Update(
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
		Title:          "stt-integrations update",
		Transform:      transform,
	})
}

func handleSttIntegrationsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SttIntegrationListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SttIntegrations.List(ctx, params, options...)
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
		Title:          "stt-integrations list",
		Transform:      transform,
	})
}

func handleSttIntegrationsDelete(ctx context.Context, cmd *cli.Command) error {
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

	return client.SttIntegrations.Delete(ctx, cmd.Value("id").(string), options...)
}

func handleSttIntegrationsDisable(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.SttIntegrations.Disable(ctx, cmd.Value("id").(string), options...)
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
		Title:          "stt-integrations disable",
		Transform:      transform,
	})
}

func handleSttIntegrationsEnable(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.SttIntegrations.Enable(ctx, cmd.Value("id").(string), options...)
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
		Title:          "stt-integrations enable",
		Transform:      transform,
	})
}

func handleSttIntegrationsReplace(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SttIntegrationReplaceParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SttIntegrations.Replace(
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
		Title:          "stt-integrations replace",
		Transform:      transform,
	})
}

func handleSttIntegrationsRetrieveDiscoverable(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SttIntegrationGetDiscoverableParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SttIntegrations.GetDiscoverable(ctx, params, options...)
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
		Title:          "stt-integrations retrieve-discoverable",
		Transform:      transform,
	})
}
