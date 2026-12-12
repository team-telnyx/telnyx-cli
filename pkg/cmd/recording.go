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

var recordingsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Retrieves the details of an existing call recording.",
	Description: "Retrieves the details of an existing call recording.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "recording-id",
			Required:  true,
			PathParam: "recording_id",
		},
	},
	Action:          handleRecordingsRetrieve,
	HideHelpCommand: true,
}

var recordingsList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "Returns a paginated list of your call recordings, with support for filtering to\nlocate specific recordings.",
	Description: "Returns a paginated list of your call recordings, with support for filtering to\nlocate specific recordings.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Filter recordings by various attributes.",
			QueryPath: "filter",
		},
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
	Action:          handleRecordingsList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[string]{
			Name:       "filter.call-control-id",
			Usage:      "If present, recordings will be filtered to those with a matching `call_control_id`.",
			InnerField: "call_control_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.call-leg-id",
			Usage:      "If present, recordings will be filtered to those with a matching call_leg_id.",
			InnerField: "call_leg_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.call-session-id",
			Usage:      "If present, recordings will be filtered to those with a matching call_session_id.",
			InnerField: "call_session_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.conference-id",
			Usage:      "Returns only recordings associated with a given conference.",
			InnerField: "conference_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.conference-region",
			Usage:      "If present, recordings will be filtered to those with a matching `conference_region`.",
			InnerField: "conference_region",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.connection-id",
			Usage:      "If present, recordings will be filtered to those with a matching `connection_id` attribute (case-sensitive).",
			InnerField: "connection_id",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.created-at",
			InnerField: "created_at",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.end-time",
			InnerField: "end_time",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.from",
			Usage:      "If present, recordings will be filtered to those with a matching `from` attribute (case-sensitive).",
			InnerField: "from",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.sip-call-id",
			Usage:      "If present, recordings will be filtered to those with a matching `sip_call_id` attribute. Matching is case-sensitive.",
			InnerField: "sip_call_id",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.start-time",
			InnerField: "start_time",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.to",
			Usage:      "If present, recordings will be filtered to those with a matching `to` attribute (case-sensitive).",
			InnerField: "to",
		},
	},
})

var recordingsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Permanently deletes the specified call recording and returns the deleted\nrecording resource. The media is removed and can no longer be downloaded.",
	Description: "Permanently deletes the specified call recording and returns the deleted\nrecording resource. The media is removed and can no longer be downloaded.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "recording-id",
			Required:  true,
			PathParam: "recording_id",
		},
	},
	Action:          handleRecordingsDelete,
	HideHelpCommand: true,
}

func handleRecordingsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("recording-id") && len(unusedArgs) > 0 {
		cmd.Set("recording-id", unusedArgs[0])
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
	_, err = client.Recordings.Get(ctx, cmd.Value("recording-id").(string), options...)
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
		Title:          "recordings retrieve",
		Transform:      transform,
	})
}

func handleRecordingsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.RecordingListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Recordings.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "recordings list",
			Transform:      transform,
		})
	} else {
		iter := client.Recordings.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "recordings list",
			Transform:      transform,
		})
	}
}

func handleRecordingsDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("recording-id") && len(unusedArgs) > 0 {
		cmd.Set("recording-id", unusedArgs[0])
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
	_, err = client.Recordings.Delete(ctx, cmd.Value("recording-id").(string), options...)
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
		Title:          "recordings delete",
		Transform:      transform,
	})
}
