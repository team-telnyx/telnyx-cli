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

var aiEmbeddingsCreate = cli.Command{
	Name:        "create",
	Usage:       "Perform embedding on a Telnyx Storage Bucket using the a embedding model. The\ncurrent supported file types are:",
	Description: "Perform embedding on a Telnyx Storage Bucket using the a embedding model. The\ncurrent supported file types are:\n\n- PDF\n- HTML\n- txt/unstructured text files\n- json\n- csv\n- audio / video (mp3, mp4, mpeg, mpga, m4a, wav, or webm ) - Max of 100mb file\n  size.\n\nAny files not matching the above types will be attempted to be embedded as\nunstructured text.\n\nThis process can be slow, so it runs in the background and the user can check\nthe status of the task using the endpoint `/ai/embeddings/{task_id}`.\n\n**Important Note**: When you update documents in a Telnyx Storage bucket, their\nassociated embeddings are automatically kept up to date. If you add or update a\nfile, it is automatically embedded. If you delete a file, the embeddings are\ndeleted for that particular file.\n\nYou can also specify a custom `loader` param. Currently the only supported\nloader value is `intercom` which loads Intercom article jsons as specified by\n[the Intercom article API](https://developers.intercom.com/docs/references/rest-api/api.intercom.io/Articles/article/)\nThis loader will split each article into paragraphs and save additional\nparameters relevant to Intercom docs, such as `article_url` and `heading`. These\nvalues will be returned by the `/v2/ai/embeddings/similarity-search` endpoint in\nthe `loader_metadata` field.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "bucket-name",
			Required: true,
			BodyPath: "bucket_name",
		},
		&requestflag.Flag[int64]{
			Name:     "document-chunk-overlap-size",
			Default:  512,
			BodyPath: "document_chunk_overlap_size",
		},
		&requestflag.Flag[int64]{
			Name:     "document-chunk-size",
			Default:  1024,
			BodyPath: "document_chunk_size",
		},
		&requestflag.Flag[string]{
			Name:     "embedding-model",
			Usage:    "Supported models to vectorize and embed documents.",
			Default:  "intfloat/multilingual-e5-large",
			BodyPath: "embedding_model",
		},
		&requestflag.Flag[string]{
			Name:     "loader",
			Usage:    "Supported types of custom document loaders for embeddings.",
			Default:  "default",
			BodyPath: "loader",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAIEmbeddingsCreate,
	HideHelpCommand: true,
}

var aiEmbeddingsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Check the status of a current embedding task. Will be one of the following:",
	Description: "Check the status of a current embedding task. Will be one of the following:\n\n- `queued` - Task is waiting to be picked up by a worker\n- `processing` - The embedding task is running\n- `success` - Task completed successfully and the bucket is embedded\n- `failure` - Task failed and no files were embedded successfully\n- `partial_success` - Some files were embedded successfully, but at least one\n  failed",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "task-id",
			Required:  true,
			PathParam: "task_id",
		},
	},
	Action:          handleAIEmbeddingsRetrieve,
	HideHelpCommand: true,
}

var aiEmbeddingsList = cli.Command{
	Name:        "list",
	Usage:       "Retrieve tasks for the user that are either `queued`, `processing`, `failed`,\n`success` or `partial_success` based on the query string. Defaults to `queued`\nand `processing`.",
	Description: "Retrieve tasks for the user that are either `queued`, `processing`, `failed`,\n`success` or `partial_success` based on the query string. Defaults to `queued`\nand `processing`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]string]{
			Name:      "status",
			Usage:     "List of task statuses i.e. `status=queued&status=processing`",
			Default:   []string{"processing", "queued"},
			QueryPath: "status",
		},
	},
	Action:          handleAIEmbeddingsList,
	HideHelpCommand: true,
}

var aiEmbeddingsSimilaritySearch = cli.Command{
	Name:        "similarity-search",
	Usage:       "Perform a similarity search on a Telnyx Storage Bucket, returning the most\nsimilar `num_docs` document chunks to the query.",
	Description: "Perform a similarity search on a Telnyx Storage Bucket, returning the most\nsimilar `num_docs` document chunks to the query.\n\nCurrently the only available distance metric is cosine similarity which will\nreturn a `distance` between 0 and 1. The lower the distance, the more similar\nthe returned document chunks are to the query. A `certainty` will also be\nreturned, which is a value between 0 and 1 where the higher the certainty, the\nmore similar the document. You can read more about Weaviate distance metrics\nhere:\n[Weaviate Docs](https://weaviate.io/developers/weaviate/config-refs/distances)\n\nIf a bucket was embedded using a custom loader, such as `intercom`, the\nadditional metadata will be returned in the `loader_metadata` field.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "bucket-name",
			Required: true,
			BodyPath: "bucket_name",
		},
		&requestflag.Flag[string]{
			Name:     "query",
			Required: true,
			BodyPath: "query",
		},
		&requestflag.Flag[int64]{
			Name:     "num-of-docs",
			Default:  3,
			BodyPath: "num_of_docs",
		},
	},
	Action:          handleAIEmbeddingsSimilaritySearch,
	HideHelpCommand: true,
}

var aiEmbeddingsURL = cli.Command{
	Name:        "url",
	Usage:       "Embed website content from a specified URL, including child pages up to 5 levels\ndeep within the same domain. The process crawls and loads content from the main\nURL and its linked pages into a Telnyx Cloud Storage bucket. As soon as each\nwebpage is added to the bucket, its content is immediately processed for\nembeddings, that can be used for\n[similarity search](https://developers.telnyx.com/api-reference/embeddings/search-for-documents)\nand [clustering](https://developers.telnyx.com/docs/inference/clusters).",
	Description: "Embed website content from a specified URL, including child pages up to 5 levels\ndeep within the same domain. The process crawls and loads content from the main\nURL and its linked pages into a Telnyx Cloud Storage bucket. As soon as each\nwebpage is added to the bucket, its content is immediately processed for\nembeddings, that can be used for\n[similarity search](https://developers.telnyx.com/api-reference/embeddings/search-for-documents)\nand [clustering](https://developers.telnyx.com/docs/inference/clusters).",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "bucket-name",
			Usage:    "Name of the bucket to store the embeddings. This bucket must already exist.",
			Required: true,
			BodyPath: "bucket_name",
		},
		&requestflag.Flag[string]{
			Name:     "url",
			Usage:    "The URL of the webpage to embed",
			Required: true,
			BodyPath: "url",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAIEmbeddingsURL,
	HideHelpCommand: true,
}

func handleAIEmbeddingsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIEmbeddingNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Embeddings.New(ctx, params, options...)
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
		Title:          "ai:embeddings create",
		Transform:      transform,
	})
}

func handleAIEmbeddingsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("task-id") && len(unusedArgs) > 0 {
		cmd.Set("task-id", unusedArgs[0])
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
	_, err = client.AI.Embeddings.Get(ctx, cmd.Value("task-id").(string), options...)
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
		Title:          "ai:embeddings retrieve",
		Transform:      transform,
	})
}

func handleAIEmbeddingsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIEmbeddingListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Embeddings.List(ctx, params, options...)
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
		Title:          "ai:embeddings list",
		Transform:      transform,
	})
}

func handleAIEmbeddingsSimilaritySearch(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIEmbeddingSimilaritySearchParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Embeddings.SimilaritySearch(ctx, params, options...)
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
		Title:          "ai:embeddings similarity-search",
		Transform:      transform,
	})
}

func handleAIEmbeddingsURL(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIEmbeddingURLParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Embeddings.URL(ctx, params, options...)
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
		Title:          "ai:embeddings url",
		Transform:      transform,
	})
}
