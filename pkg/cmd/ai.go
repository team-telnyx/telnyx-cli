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

var aiRetrieveConversationHistories = cli.Command{
	Name:        "retrieve-conversation-histories",
	Usage:       "Performs semantic vector search across conversation history records.",
	Description: "Performs semantic vector search across conversation history records.\n\n**How it works:**\n\n1. The query text is embedded into a 1024-dimensional vector using the\n   multilingual-e5-large model.\n2. The vector is compared against indexed record chunks using semantic\n   similarity search.\n3. When no region is specified, all regions are queried in parallel (fan-out)\n   and results are merged by score.\n4. Results are ranked by similarity score (descending) and paginated via\n   `page[number]` / `page[size]`.\n\n**Authentication:** Requires a Telnyx API key via `Authorization: Bearer <key>`.\nResults are automatically scoped to the caller's organization —\n`organization_id` is injected from the auth token and cannot be overridden.\n\n**Chunking:** Records are split into chunks of up to 480 tokens with 64-token\noverlap at ingestion time. Each search result represents a single chunk, with\n`chunk_index` and `chunk_total` indicating its position within the original\nrecord.\n\n**Filtering:** Use `filter[field][operator]=value` query parameters to narrow\nresults before vector search.\n\nTop-level filterable fields: `user_id`, `region`, `record_id`,\n`record_created_at`, `ingested_at`, `retention`\n\nNote: `retention` is filter-only — it can be used to narrow results but is not\nreturned in the response body.\n\nMetadata fields: any field not in the list above is resolved to\n`data.metadata.<field>` (e.g., `filter[language]=en` →\n`data.metadata.language`).\n\nSupported filter operators:\n\n- `eq` — exact match (default when no operator specified)\n- `in` — match any of comma-separated values\n- `gte`, `gt`, `lte`, `lt` — range comparisons (useful for date filtering)\n- `contains` — wildcard substring match\n\n**Examples:**\n\n- `GET /v2/ai/conversation_histories?q=billing+issue&page[size]=10`\n- `GET /v2/ai/conversation_histories?q=setup+guide&region=USA&min_score=0.5`\n- `GET /v2/ai/conversation_histories?q=refund&filter[record_created_at][gte]=2026-01-01T00:00:00Z`\n- `GET /v2/ai/conversation_histories?q=outage&filter[region][in]=USA,DEU`\n- `GET /v2/ai/conversation_histories?q=hold+time&filter[language]=en`\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "q",
			Usage:     "Natural language search query. The text is embedded into a 1024-dimensional vector and compared against indexed record chunks using semantic similarity.",
			Required:  true,
			QueryPath: "q",
		},
		&requestflag.Flag[any]{
			Name:      "filter-ingested-at-gte",
			Usage:     "Only include records ingested (chunked, embedded, and indexed) on or after this ISO 8601 timestamp.",
			QueryPath: "filter[ingested_at][gte]",
		},
		&requestflag.Flag[any]{
			Name:      "filter-ingested-at-lte",
			Usage:     "Only include records ingested (chunked, embedded, and indexed) on or before this ISO 8601 timestamp.",
			QueryPath: "filter[ingested_at][lte]",
		},
		&requestflag.Flag[any]{
			Name:      "filter-record-created-at-gte",
			Usage:     "Only include records whose original creation time is on or after this ISO 8601 timestamp.",
			QueryPath: "filter[record_created_at][gte]",
		},
		&requestflag.Flag[any]{
			Name:      "filter-record-created-at-lte",
			Usage:     "Only include records whose original creation time is on or before this ISO 8601 timestamp.",
			QueryPath: "filter[record_created_at][lte]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-record-id",
			Usage:     "Filter to chunks belonging to a specific parent record (exact match).",
			QueryPath: "filter[record_id]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-region-in",
			Usage:     "Filter by the region stored on the record. Comma-separated to match multiple regions (USA, DEU, AUS, UAE). Distinct from the `region` parameter, which selects which cluster(s) are queried.",
			QueryPath: "filter[region][in]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-retention",
			Usage:     "Filter by retention policy (exact match). Filter-only: not returned in the response body.",
			QueryPath: "filter[retention]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-user-id",
			Usage:     "Filter to records owned by a specific user (exact match).",
			QueryPath: "filter[user_id]",
		},
		&requestflag.Flag[float64]{
			Name:      "min-score",
			Usage:     "Minimum cosine similarity score threshold (0.0 to 1.0). Results below this threshold are excluded.",
			Default:   0,
			QueryPath: "min_score",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "Page number to return (1-based). Defaults to 1.",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "Number of results per page. Defaults to 20, maximum 100.",
			Default:   20,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[string]{
			Name:      "region",
			Usage:     "Restrict search to a specific region. When omitted, all regions are queried in parallel (fan-out) and results are merged by similarity score.",
			QueryPath: "region",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleAIRetrieveConversationHistories,
	HideHelpCommand: true,
}

var aiRetrieveSandboxAccess = cli.Command{
	Name:            "retrieve-sandbox-access",
	Usage:           "Tells you whether Sandboxes is enabled for your organization. During the\ninvite-only preview, only enabled organizations can use the other Sandboxes\nendpoints; for any other organization they answer\n`403 sandboxes_not_whitelisted`. This endpoint answers `200` either way.",
	Description:     "Tells you whether Sandboxes is enabled for your organization. During the\ninvite-only preview, only enabled organizations can use the other Sandboxes\nendpoints; for any other organization they answer\n`403 sandboxes_not_whitelisted`. This endpoint answers `200` either way.\n\n`whitelisted: true` doesn't override the other checks: account verification,\nquotas, and `sandboxes_disabled` or `sandbox_creation_paused` still apply.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleAIRetrieveSandboxAccess,
	HideHelpCommand: true,
}

var aiRetrieveSandboxGPUTypes = cli.Command{
	Name:        "retrieve-sandbox-gpu-types",
	Usage:       "Lists the GPU types you can rent: each with its GPU count per node, the CPU,\nmemory and disk a sandbox of that type gets per GPU, and prices.",
	Description: "Lists the GPU types you can rent: each with its GPU count per node, the CPU,\nmemory and disk a sandbox of that type gets per GPU, and prices.\n\nA sandbox's `gpu.count` must be one of the type's `allowed_counts`. Currently\neach type lists exactly one, its node's GPU count, so a sandbox rents the whole\nnode; read the count from this list rather than hard-coding it. A sandbox's CPU,\nmemory and disk are the type's per-GPU defaults × its GPU count. Requesting a\ntype or count that isn't listed fails with `resources_not_allowed`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "Page number (1-based).",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "Number of items per page (max 100).",
			Default:   20,
			QueryPath: "page[size]",
		},
	},
	Action:          handleAIRetrieveSandboxGPUTypes,
	HideHelpCommand: true,
}

var aiSummarize = cli.Command{
	Name:        "summarize",
	Usage:       "Generate a summary of a file's contents.",
	Description: "Generate a summary of a file's contents.\n\nSupports the following text formats:\n\n- PDF, HTML, txt, json, csv\n\nSupports the following media formats (billed for both the transcription and\nsummary):\n\n- flac, mp3, mp4, mpeg, mpga, m4a, ogg, wav, or webm\n- Up to 100 MB",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "bucket",
			Usage:    "The name of the bucket that contains the file to be summarized.",
			Required: true,
			BodyPath: "bucket",
		},
		&requestflag.Flag[string]{
			Name:     "filename",
			Usage:    "The name of the file to be summarized.",
			Required: true,
			BodyPath: "filename",
		},
		&requestflag.Flag[string]{
			Name:     "system-prompt",
			Usage:    "A system prompt to guide the summary generation.",
			BodyPath: "system_prompt",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAISummarize,
	HideHelpCommand: true,
}

func handleAIRetrieveConversationHistories(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIGetConversationHistoriesParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.AI.GetConversationHistories(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai retrieve-conversation-histories",
			Transform:      transform,
		})
	} else {
		iter := client.AI.GetConversationHistoriesAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai retrieve-conversation-histories",
			Transform:      transform,
		})
	}
}

func handleAIRetrieveSandboxAccess(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.AI.GetSandboxAccess(ctx, options...)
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
		Title:          "ai retrieve-sandbox-access",
		Transform:      transform,
	})
}

func handleAIRetrieveSandboxGPUTypes(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIGetSandboxGPUTypesParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.GetSandboxGPUTypes(ctx, params, options...)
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
		Title:          "ai retrieve-sandbox-gpu-types",
		Transform:      transform,
	})
}

func handleAISummarize(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AISummarizeParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Summarize(ctx, params, options...)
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
		Title:          "ai summarize",
		Transform:      transform,
	})
}
