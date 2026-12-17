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

var aiOpenAICreateResponse = requestflag.WithInnerFlags(cli.Command{
	Name:        "create-response",
	Usage:       "Create a response using Telnyx's OpenAI-compatible Responses API. This endpoint\nis compatible with the\n[OpenAI Responses API](https://developers.openai.com/api/reference/responses/overview)\nand may be used with the OpenAI JS or Python SDK by setting the base URL to\n`https://api.telnyx.com/v2/ai/openai`.",
	Description: "Create a response using Telnyx's OpenAI-compatible Responses API. This endpoint\nis compatible with the\n[OpenAI Responses API](https://developers.openai.com/api/reference/responses/overview)\nand may be used with the OpenAI JS or Python SDK by setting the base URL to\n`https://api.telnyx.com/v2/ai/openai`.\n\nThe `conversation` parameter refers to a Telnyx Conversation rather than an\nOpenAI-hosted conversation object. To persist a thread across turns, first\n[create a conversation](https://developers.telnyx.com/api-reference/conversations/create-a-conversation)\nwith `POST /ai/conversations`, then pass that conversation's `id` in the\nResponses request as `conversation`. The endpoint appends the new input,\nassistant output, reasoning, and tool-call messages to that conversation. Reuse\nthe same `conversation` id on subsequent Responses requests, including\ntool-result followups, so the model receives the prior context.\n\nIf `conversation` is omitted, the request is processed without persisting\nmessages to a Telnyx conversation. Use the Conversations API to manage history:\n[list conversations](https://developers.telnyx.com/api-reference/conversations/list-conversations)\n(optionally filtered by metadata),\n[fetch messages](https://developers.telnyx.com/api-reference/conversations/get-conversation-messages)\nfor a conversation, and optionally\n[add messages](https://developers.telnyx.com/api-reference/conversations/create-message)\noutside the Responses flow.\n\nYou can attach arbitrary metadata when creating a conversation (for example to\ntag the conversation's source, channel, or user) and later filter by it when\nlisting conversations.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "conversation",
			Usage:    "Optional Telnyx Conversation ID from `POST /ai/conversations`. When provided, Telnyx stores this turn on that conversation and uses the conversation's prior messages as context. Reuse the same ID for subsequent turns and tool-result followups. Omit it for a non-persisted, stateless response.",
			BodyPath: "conversation",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "input",
			Usage:    "The input items for this turn, using the OpenAI Responses API input format.",
			BodyPath: "input",
		},
		&requestflag.Flag[string]{
			Name:     "instructions",
			Usage:    "Optional system/developer instructions for the model. When used with a persisted `conversation`, send these on the first request that creates the thread; subsequent turns can rely on the stored history.",
			BodyPath: "instructions",
		},
		&requestflag.Flag[string]{
			Name:     "mode",
			Usage:    "How strictly `region` is applied. `preferred` (the default when `region` is set) tries that region first and falls back to another when the model cannot be served there, so a request that would have succeeded still succeeds. `strict` pins the request: it is served from that region or it fails with a 422, never redirected to another region. Requires `region`.",
			Default:  "preferred",
			BodyPath: "mode",
		},
		&requestflag.Flag[string]{
			Name:     "model",
			Usage:    "Model identifier to use for the response, for example `zai-org/GLM-5.1-FP8` or another model available from the Telnyx OpenAI-compatible models endpoint.",
			BodyPath: "model",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "reasoning",
			BodyPath: "reasoning",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Optional data-residency region the request should be served from, using the same vocabulary as your account's Data Locality setting. Behavior depends on `mode`. Supported for Telnyx-hosted models only: a request routed to an external provider never passes through Telnyx model routing, so a region cannot be enforced for it. Omit for today's latency-based routing.",
			BodyPath: "region",
		},
		&requestflag.Flag[string]{
			Name:     "service-tier",
			Usage:    "The service tier to use for this request. Supported values vary by model; use `GET /v2/ai/openai/models` and inspect the model's `service_tiers` field. If omitted, Telnyx-hosted models use `default`.",
			BodyPath: "service_tier",
		},
		&requestflag.Flag[bool]{
			Name:     "stream",
			Usage:    "Set to `true` to stream Server-Sent Events, matching OpenAI's Responses streaming format.",
			BodyPath: "stream",
		},
	},
	Action:          handleAIOpenAICreateResponse,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"reasoning": {
		&requestflag.InnerFlag[string]{
			Name:       "reasoning.effort",
			Usage:      "Controls the reasoning effort for models that support it. Same values and semantics as reasoning_effort on Chat Completions.",
			InnerField: "effort",
		},
	},
})

var aiOpenAIListModels = cli.Command{
	Name:            "list-models",
	Usage:           "Lists every model currently available to your account on Telnyx Inference,\nincluding SOTA open-source LLMs hosted on Telnyx GPUs (for example\n`moonshotai/Kimi-K2.6`, `zai-org/GLM-5.1-FP8`, and `MiniMaxAI/MiniMax-M2.7`),\nembedding models, and any fine-tuned models you have created.",
	Description:     "Lists every model currently available to your account on Telnyx Inference,\nincluding SOTA open-source LLMs hosted on Telnyx GPUs (for example\n`moonshotai/Kimi-K2.6`, `zai-org/GLM-5.1-FP8`, and `MiniMaxAI/MiniMax-M2.7`),\nembedding models, and any fine-tuned models you have created.\n\nEach entry is a `ModelMetadata` object describing the model id, owner, task,\ncontext length, supported languages, billing tier, pricing per 1M tokens,\ndeployment regions, and whether the model supports vision or fine-tuning. Use\nthis endpoint to discover model ids you can pass to\n`POST /v2/ai/openai/chat/completions`.\n\nModel ids follow the `{organization}/{model_name}` convention from Hugging Face\n(for example `moonshotai/Kimi-K2.6`). This endpoint is OpenAI-compatible:\nclients pointed at `https://api.telnyx.com/v2/ai/openai` can call\n`client.models.list()` to retrieve the same payload.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleAIOpenAIListModels,
	HideHelpCommand: true,
}

func handleAIOpenAICreateResponse(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIOpenAINewResponseParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.OpenAI.NewResponse(ctx, params, options...)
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
		Title:          "ai:openai create-response",
		Transform:      transform,
	})
}

func handleAIOpenAIListModels(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.AI.OpenAI.ListModels(ctx, options...)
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
		Title:          "ai:openai list-models",
		Transform:      transform,
	})
}
