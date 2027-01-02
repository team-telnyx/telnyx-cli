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

var aiOpenAIChatCreateCompletion = requestflag.WithInnerFlags(cli.Command{
	Name:        "create-completion",
	Usage:       "Chat with a language model. This endpoint is consistent with the\n[OpenAI Chat Completions API](https://platform.openai.com/docs/api-reference/chat)\nand may be used with the OpenAI JS or Python SDK by setting the base URL to\n`https://api.telnyx.com/v2/ai/openai`.",
	Description: "Chat with a language model. This endpoint is consistent with the\n[OpenAI Chat Completions API](https://platform.openai.com/docs/api-reference/chat)\nand may be used with the OpenAI JS or Python SDK by setting the base URL to\n`https://api.telnyx.com/v2/ai/openai`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]map[string]any]{
			Name:     "message",
			Usage:    "A list of the previous chat messages for context.",
			Required: true,
			BodyPath: "messages",
		},
		&requestflag.Flag[string]{
			Name:     "api-key-ref",
			Usage:    "If you are using an external inference provider like xAI or OpenAI, this field allows you to pass along a reference to your API key. After creating an [integration secret](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret) for you API key, pass the secret's `identifier` in this field.",
			BodyPath: "api_key_ref",
		},
		&requestflag.Flag[int64]{
			Name:     "best-of",
			Usage:    "This is used with `use_beam_search` to determine how many candidate beams to explore.",
			BodyPath: "best_of",
		},
		&requestflag.Flag[bool]{
			Name:     "early-stopping",
			Usage:    "This is used with `use_beam_search`. If `true`, generation stops as soon as there are `best_of` complete candidates; if `false`, a heuristic is applied and the generation stops when is it very unlikely to find better candidates.",
			Default:  false,
			BodyPath: "early_stopping",
		},
		&requestflag.Flag[bool]{
			Name:     "enable-thinking",
			Usage:    "Whether to enable the thinking/reasoning phase for models that support it (e.g., QwQ, Qwen3). When set to false, the model will skip the internal reasoning step and respond directly, which can reduce latency. Defaults to true.",
			Default:  true,
			BodyPath: "enable_thinking",
		},
		&requestflag.Flag[float64]{
			Name:     "frequency-penalty",
			Usage:    "Higher values will penalize the model from repeating the same output tokens.",
			Default:  0,
			BodyPath: "frequency_penalty",
		},
		&requestflag.Flag[float64]{
			Name:     "length-penalty",
			Usage:    "This is used with `use_beam_search` to prefer shorter or longer completions.",
			Default:  1,
			BodyPath: "length_penalty",
		},
		&requestflag.Flag[bool]{
			Name:     "logprobs",
			Usage:    "Whether to return log probabilities of the output tokens or not. If true, returns the log probabilities of each output token returned in the `content` of `message`.",
			Default:  false,
			BodyPath: "logprobs",
		},
		&requestflag.Flag[*int64]{
			Name:     "max-tokens",
			Usage:    "Maximum number of completion (output) tokens, including reasoning and answer tokens combined. An omitted or null limit defaults to 8192 unless the model is excluded from that default; excluded models leave the limit to the serving engine. Explicit values and applied defaults are clamped to the model's max_completion_tokens metadata when that ceiling is set (see GET /v2/ai/openai/models). An omitted limit on an excluded model remains unset even when metadata declares a ceiling. Input and output together must fit the model's context window. Set an explicit limit when a bounded generation budget is required. For example, omitted or null limits default to 8192 for `zai-org/GLM-5.3` and `zai-org/GLM-5.3-Flash`. Hosted exclusions include `moonshotai/Kimi-K3`, `moonshotai/Kimi-K2.6`, `moonshotai/Kimi-K2.5`, `zai-org/GLM-5.2`, `zai-org/GLM-5.1-FP8`, `MiniMaxAI/MiniMax-M3-MXFP8`, `MiniMaxAI/MiniMax-M2.7`, `Qwen/Qwen3.8-27B`, `Qwen/Qwen3-235B-A22B`, `meta-llama/Llama-3.3-70B-Instruct`, `meta-llama/Meta-Llama-3.1-70B-Instruct`, `meta-llama/Meta-Llama-3.1-8B-Instruct` and `google/gemma-2b-it`. Legacy external and fine-tuned model IDs can also bypass the default; model discovery reports completion ceilings, not whether this default applies. Set an explicit limit for predictable behavior across models.",
			BodyPath: "max_tokens",
		},
		&requestflag.Flag[float64]{
			Name:     "min-p",
			Usage:    "This is an alternative to `top_p` that [many prefer](https://github.com/huggingface/transformers/issues/27670). Must be in [0, 1].",
			BodyPath: "min_p",
		},
		&requestflag.Flag[string]{
			Name:     "mode",
			Usage:    "How strictly `region` is applied. `preferred` (the default when `region` is set) tries that region first and falls back to another when the model cannot be served there, so a request that would have succeeded still succeeds. `strict` pins the request: it is served from that region or it fails with a 422, never redirected to another region. Requires `region`.",
			Default:  "preferred",
			BodyPath: "mode",
		},
		&requestflag.Flag[string]{
			Name:     "model",
			Usage:    "The language model to chat with.",
			Default:  "meta-llama/Meta-Llama-3.1-8B-Instruct",
			BodyPath: "model",
		},
		&requestflag.Flag[float64]{
			Name:     "n",
			Usage:    "This will return multiple choices for you instead of a single chat completion.",
			BodyPath: "n",
		},
		&requestflag.Flag[float64]{
			Name:     "presence-penalty",
			Usage:    "Higher values will penalize the model from repeating the same output tokens.",
			Default:  0,
			BodyPath: "presence_penalty",
		},
		&requestflag.Flag[string]{
			Name:     "reasoning-effort",
			Usage:    "Controls the reasoning effort for models that support it. When set, the model spends more or less compute on internal reasoning before generating its response. Supported values: none, minimal, low, medium, high, xhigh, max. Not all models support all values; each model's accepted set is returned as `supported_reasoning_efforts` in the model list. An unsupported value is rejected with a 400 error naming the value and the supported set. When omitted, reasoning models use their default effort level. On the Responses API the same control is `reasoning.effort`.",
			BodyPath: "reasoning_effort",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Optional data-residency region the request should be served from, using the same vocabulary as your account's Data Locality setting. Behavior depends on `mode`. Supported for Telnyx-hosted models only: a request routed to an external provider never passes through Telnyx model routing, so a region cannot be enforced for it. Omit for today's latency-based routing.",
			BodyPath: "region",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "response-format",
			Usage:    "Controls the format of the model output. `json_object` guarantees valid JSON output without defining a schema; `json_schema` constrains the output to the JSON schema you supply via the `json_schema` property and is the supported way to get guaranteed structured output on Telnyx-hosted models.",
			BodyPath: "response_format",
		},
		&requestflag.Flag[int64]{
			Name:     "seed",
			Usage:    "If specified, the system will make a best effort to sample deterministically, such that repeated requests with the same `seed` and parameters should return the same result.",
			BodyPath: "seed",
		},
		&requestflag.Flag[string]{
			Name:     "service-tier",
			Usage:    "The service tier to use for this request. Supported values vary by model; use `GET /v2/ai/openai/models` and inspect the model's `service_tiers` field. If omitted, Telnyx-hosted models use `default`.",
			BodyPath: "service_tier",
		},
		&requestflag.Flag[any]{
			Name:     "stop",
			Usage:    "Up to 4 sequences where the API will stop generating further tokens. The returned text will not contain the stop sequence.",
			BodyPath: "stop",
		},
		&requestflag.Flag[bool]{
			Name:     "stream",
			Usage:    "Whether or not to stream data-only server-sent events as they become available.",
			Default:  false,
			BodyPath: "stream",
		},
		&requestflag.Flag[float64]{
			Name:     "temperature",
			Usage:    `Adjusts the "creativity" of the model. Lower values make the model more deterministic and repetitive, while higher values make the model more random and creative.`,
			Default:  0.1,
			BodyPath: "temperature",
		},
		&requestflag.Flag[string]{
			Name:     "tool-choice",
			Usage:    `Allowed values: "none", "auto", "required".`,
			BodyPath: "tool_choice",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "tool",
			Usage:    "The `function` tool type follows the same schema as the [OpenAI Chat Completions API](https://platform.openai.com/docs/api-reference/chat). The `retrieval` tool type is unique to Telnyx. You may pass a list of [embedded storage buckets](https://developers.telnyx.com/api-reference/embeddings/embed-documents) for retrieval-augmented generation.",
			BodyPath: "tools",
		},
		&requestflag.Flag[int64]{
			Name:     "top-logprobs",
			Usage:    "This is used with `logprobs`. An integer between 0 and 20 specifying the number of most likely tokens to return at each token position, each with an associated log probability.",
			BodyPath: "top_logprobs",
		},
		&requestflag.Flag[float64]{
			Name:     "top-p",
			Usage:    "An alternative or complement to `temperature`. This adjusts how many of the top possibilities to consider.",
			BodyPath: "top_p",
		},
		&requestflag.Flag[bool]{
			Name:     "use-beam-search",
			Usage:    "Setting this to `true` will allow the model to [explore more completion options](https://huggingface.co/blog/how-to-generate#beam-search). This is not supported by OpenAI.",
			Default:  false,
			BodyPath: "use_beam_search",
		},
	},
	Action:          handleAIOpenAIChatCreateCompletion,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"message": {
		&requestflag.InnerFlag[any]{
			Name:       "message.content",
			InnerField: "content",
		},
		&requestflag.InnerFlag[string]{
			Name:       "message.role",
			Usage:      `Allowed values: "system", "user", "assistant", "tool".`,
			InnerField: "role",
		},
	},
})

func handleAIOpenAIChatCreateCompletion(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIOpenAIChatNewCompletionParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.OpenAI.Chat.NewCompletion(ctx, params, options...)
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
		Title:          "ai:openai:chat create-completion",
		Transform:      transform,
	})
}
