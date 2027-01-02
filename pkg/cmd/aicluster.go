// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/team-telnyx/telnyx-cli/internal/apiquery"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
	"github.com/team-telnyx/telnyx-go/v4"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var aiClustersRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Fetch the results of a clustering task, including the discovered clusters.",
	Description: "Fetch the results of a clustering task, including the discovered clusters.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "task-id",
			Required:  true,
			PathParam: "task_id",
		},
		&requestflag.Flag[bool]{
			Name:      "show-subclusters",
			Usage:     "Whether or not to include subclusters and their nodes in the response.",
			Default:   false,
			QueryPath: "show_subclusters",
		},
		&requestflag.Flag[int64]{
			Name:      "top-n-nodes",
			Usage:     "The number of nodes in the cluster to return in the response. Nodes will be sorted by their centrality within the cluster.",
			Default:   0,
			QueryPath: "top_n_nodes",
		},
	},
	Action:          handleAIClustersRetrieve,
	HideHelpCommand: true,
}

var aiClustersList = cli.Command{
	Name:        "list",
	Usage:       "Retrieve a paginated list of clustering tasks and their statuses.",
	Description: "Retrieve a paginated list of clustering tasks and their statuses.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[int64]{
			Name:      "page-number",
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleAIClustersList,
	HideHelpCommand: true,
}

var aiClustersDelete = cli.Command{
	Name:        "delete",
	Usage:       "Delete a clustering task and its computed results.",
	Description: "Delete a clustering task and its computed results.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "task-id",
			Required:  true,
			PathParam: "task_id",
		},
	},
	Action:          handleAIClustersDelete,
	HideHelpCommand: true,
}

var aiClustersCompute = cli.Command{
	Name:        "compute",
	Usage:       "Starts a background task to compute how the data in an\n[embedded storage bucket](https://developers.telnyx.com/api-reference/embeddings/embed-documents)\nis clustered. This helps identify common themes and patterns in the data.",
	Description: "Starts a background task to compute how the data in an\n[embedded storage bucket](https://developers.telnyx.com/api-reference/embeddings/embed-documents)\nis clustered. This helps identify common themes and patterns in the data.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "bucket",
			Usage:    "The embedded storage bucket to compute the clusters from. The bucket must already be [embedded](https://developers.telnyx.com/api-reference/embeddings/embed-documents).",
			Required: true,
			BodyPath: "bucket",
		},
		&requestflag.Flag[[]string]{
			Name:     "file",
			Usage:    "Array of files to filter which are included.",
			BodyPath: "files",
		},
		&requestflag.Flag[int64]{
			Name:     "min-cluster-size",
			Usage:    "Smallest number of related text chunks to qualify as a cluster. Top-level clusters should be thought of as identifying broad themes in your data.",
			Default:  25,
			BodyPath: "min_cluster_size",
		},
		&requestflag.Flag[int64]{
			Name:     "min-subcluster-size",
			Usage:    "Smallest number of related text chunks to qualify as a sub-cluster. Sub-clusters should be thought of as identifying more specific topics within a broader theme.",
			Default:  5,
			BodyPath: "min_subcluster_size",
		},
		&requestflag.Flag[string]{
			Name:     "prefix",
			Usage:    "Prefix to filter whcih files in the buckets are included.",
			BodyPath: "prefix",
		},
	},
	Action:          handleAIClustersCompute,
	HideHelpCommand: true,
}

var aiClustersFetchGraph = cli.Command{
	Name:        "fetch-graph",
	Usage:       "Fetch a visualization image of the clusters computed by a clustering task.",
	Description: "Fetch a visualization image of the clusters computed by a clustering task.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "task-id",
			Required:  true,
			PathParam: "task_id",
		},
		&requestflag.Flag[int64]{
			Name:      "cluster-id",
			Usage:     "Filter results by cluster id.",
			QueryPath: "cluster_id",
		},
		&requestflag.Flag[string]{
			Name:    "output",
			Aliases: []string{"o"},
			Usage:   "The file where the response contents will be stored. Use the value '-' to force output to stdout.",
		},
	},
	Action:          handleAIClustersFetchGraph,
	HideHelpCommand: true,
}

func handleAIClustersRetrieve(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIClusterGetParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Clusters.Get(
		ctx,
		cmd.Value("task-id").(string),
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
		Title:          "ai:clusters retrieve",
		Transform:      transform,
	})
}

func handleAIClustersList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIClusterListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.AI.Clusters.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:clusters list",
			Transform:      transform,
		})
	} else {
		iter := client.AI.Clusters.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:clusters list",
			Transform:      transform,
		})
	}
}

func handleAIClustersDelete(ctx context.Context, cmd *cli.Command) error {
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

	return client.AI.Clusters.Delete(ctx, cmd.Value("task-id").(string), options...)
}

func handleAIClustersCompute(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIClusterComputeParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Clusters.Compute(ctx, params, options...)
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
		Title:          "ai:clusters compute",
		Transform:      transform,
	})
}

func handleAIClustersFetchGraph(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIClusterFetchGraphParams{}

	response, err := client.AI.Clusters.FetchGraph(
		ctx,
		cmd.Value("task-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}
	message, err := writeBinaryResponse(response, os.Stdout, cmd.String("output"))
	if message != "" {
		fmt.Println(message)
	}
	return err
}
