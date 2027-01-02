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

var aiOpenAIEmbeddingsCreateEmbeddings = cli.Command{
	Name:        "create-embeddings",
	Usage:       "Creates an embedding vector representing the input text. This endpoint is\ncompatible with the\n[OpenAI Embeddings API](https://platform.openai.com/docs/api-reference/embeddings)\nand may be used with the OpenAI JS or Python SDK by setting the base URL to\n`https://api.telnyx.com/v2/ai/openai`.",
	Description: "Creates an embedding vector representing the input text. This endpoint is\ncompatible with the\n[OpenAI Embeddings API](https://platform.openai.com/docs/api-reference/embeddings)\nand may be used with the OpenAI JS or Python SDK by setting the base URL to\n`https://api.telnyx.com/v2/ai/openai`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[any]{
			Name:     "input",
			Usage:    "Input text to embed. Can be a string or array of strings.",
			Required: true,
			BodyPath: "input",
		},
		&requestflag.Flag[string]{
			Name:     "model",
			Usage:    "ID of the model to use. Use the List embedding models endpoint to see available models.",
			Required: true,
			BodyPath: "model",
		},
		&requestflag.Flag[int64]{
			Name:     "dimensions",
			Usage:    "The number of dimensions the resulting output embeddings should have. Only supported in some models.",
			BodyPath: "dimensions",
		},
		&requestflag.Flag[string]{
			Name:     "encoding-format",
			Usage:    "The format to return the embeddings in.",
			Default:  "float",
			BodyPath: "encoding_format",
		},
		&requestflag.Flag[string]{
			Name:     "user",
			Usage:    "A unique identifier representing your end-user for monitoring and abuse detection.",
			BodyPath: "user",
		},
	},
	Action:          handleAIOpenAIEmbeddingsCreateEmbeddings,
	HideHelpCommand: true,
}

var aiOpenAIEmbeddingsListEmbeddingModels = cli.Command{
	Name:            "list-embedding-models",
	Usage:           "Returns a list of available embedding models. This endpoint is compatible with\nthe OpenAI Models API format.",
	Description:     "Returns a list of available embedding models. This endpoint is compatible with\nthe OpenAI Models API format.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleAIOpenAIEmbeddingsListEmbeddingModels,
	HideHelpCommand: true,
}

func handleAIOpenAIEmbeddingsCreateEmbeddings(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIOpenAIEmbeddingNewEmbeddingsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.OpenAI.Embeddings.NewEmbeddings(ctx, params, options...)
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
		Title:          "ai:openai:embeddings create-embeddings",
		Transform:      transform,
	})
}

func handleAIOpenAIEmbeddingsListEmbeddingModels(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.AI.OpenAI.Embeddings.ListEmbeddingModels(ctx, options...)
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
		Title:          "ai:openai:embeddings list-embedding-models",
		Transform:      transform,
	})
}
