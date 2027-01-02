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

var aiConversationsQualityList = cli.Command{
	Name:        "list",
	Usage:       "List per-call quality records of AI Assistant voice calls, newest call first,\nfiltered by assistant, assistant version and the time the call ended. See\n[Call quality signals](https://developers.telnyx.com/docs/inference/ai-insights/call-quality)\nfor definitions.",
	Description: "List per-call quality records of AI Assistant voice calls, newest call first,\nfiltered by assistant, assistant version and the time the call ended. See\n[Call quality signals](https://developers.telnyx.com/docs/inference/ai-insights/call-quality)\nfor definitions.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "assistant-id",
			Usage:     "Only calls handled by this assistant.",
			QueryPath: "assistant_id",
		},
		&requestflag.Flag[string]{
			Name:      "assistant-version-id",
			Usage:     "Only calls that ran this assistant version.",
			QueryPath: "assistant_version_id",
		},
		&requestflag.Flag[any]{
			Name:      "ended-at-gte",
			Usage:     "Only calls that ended at or after this time (ISO 8601).",
			QueryPath: "ended_at[gte]",
		},
		&requestflag.Flag[any]{
			Name:      "ended-at-lte",
			Usage:     "Only calls that ended at or before this time (ISO 8601).",
			QueryPath: "ended_at[lte]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "Page number (1-based).",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "Records per page.",
			Default:   20,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleAIConversationsQualityList,
	HideHelpCommand: true,
}

var aiConversationsQualityGet = cli.Command{
	Name:        "get",
	Usage:       "Retrieve the per-call quality record of an AI Assistant voice call. See\n[Call quality signals](https://developers.telnyx.com/docs/inference/ai-insights/call-quality)\nfor definitions.",
	Description: "Retrieve the per-call quality record of an AI Assistant voice call. See\n[Call quality signals](https://developers.telnyx.com/docs/inference/ai-insights/call-quality)\nfor definitions.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "conversation-id",
			Required:  true,
			PathParam: "conversation_id",
		},
	},
	Action:          handleAIConversationsQualityGet,
	HideHelpCommand: true,
}

func handleAIConversationsQualityList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIConversationQualityListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.AI.Conversations.Quality.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:conversations:quality list",
			Transform:      transform,
		})
	} else {
		iter := client.AI.Conversations.Quality.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:conversations:quality list",
			Transform:      transform,
		})
	}
}

func handleAIConversationsQualityGet(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("conversation-id") && len(unusedArgs) > 0 {
		cmd.Set("conversation-id", unusedArgs[0])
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
	_, err = client.AI.Conversations.Quality.Get(ctx, cmd.Value("conversation-id").(string), options...)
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
		Title:          "ai:conversations:quality get",
		Transform:      transform,
	})
}
