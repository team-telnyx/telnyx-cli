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

var roomRecordingsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the recording identified by `room_recording_id`, including its room,\nsession, participant, status, media details, lifecycle timestamps, and download\nURL.",
	Description: "Returns the recording identified by `room_recording_id`, including its room,\nsession, participant, status, media details, lifecycle timestamps, and download\nURL.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "room-recording-id",
			Required:  true,
			PathParam: "room_recording_id",
		},
	},
	Action:          handleRoomRecordingsRetrieve,
	HideHelpCommand: true,
}

var roomRecordingsList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "Returns a paginated list of room recordings. Filter recordings by room, session,\nparticipant, recording type, status, duration, or start and end dates.",
	Description: "Returns a paginated list of room recordings. Filter recordings by room, session,\nparticipant, recording type, status, duration, or start and end dates.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Originally: filter[date_ended_at][eq], filter[date_ended_at][gte], filter[date_ended_at][lte], filter[date_started_at][eq], filter[date_started_at][gte], filter[date_started_at][lte], filter[room_id], filter[participant_id], filter[session_id], filter[status], filter[type], filter[duration_secs]",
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
	Action:          handleRoomRecordingsList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.date-ended-at",
			InnerField: "date_ended_at",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.date-started-at",
			InnerField: "date_started_at",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "filter.duration-secs",
			Usage:      "duration_secs greater or equal for filtering room recordings.",
			InnerField: "duration_secs",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.participant-id",
			Usage:      "participant_id for filtering room recordings.",
			InnerField: "participant_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.room-id",
			Usage:      "room_id for filtering room recordings.",
			InnerField: "room_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.session-id",
			Usage:      "session_id for filtering room recordings.",
			InnerField: "session_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.status",
			Usage:      "status for filtering room recordings.",
			InnerField: "status",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.type",
			Usage:      "type for filtering room recordings.",
			InnerField: "type",
		},
	},
})

var roomRecordingsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Synchronously deletes the specified video room recording. The recording's media\nis removed permanently.",
	Description: "Synchronously deletes the specified video room recording. The recording's media\nis removed permanently.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "room-recording-id",
			Required:  true,
			PathParam: "room_recording_id",
		},
	},
	Action:          handleRoomRecordingsDelete,
	HideHelpCommand: true,
}

var roomRecordingsDeleteBulk = requestflag.WithInnerFlags(cli.Command{
	Name:        "delete-bulk",
	Usage:       "Deletes the room recordings that match the supplied filters and returns the\nnumber of recordings affected. Filters support room, session, participant,\nrecording type, status, duration, and start or end dates.",
	Description: "Deletes the room recordings that match the supplied filters and returns the\nnumber of recordings affected. Filters support room, session, participant,\nrecording type, status, duration, and start or end dates.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Originally: filter[date_ended_at][eq], filter[date_ended_at][gte], filter[date_ended_at][lte], filter[date_started_at][eq], filter[date_started_at][gte], filter[date_started_at][lte], filter[room_id], filter[participant_id], filter[session_id], filter[status], filter[type], filter[duration_secs]",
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
	},
	Action:          handleRoomRecordingsDeleteBulk,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.date-ended-at",
			InnerField: "date_ended_at",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.date-started-at",
			InnerField: "date_started_at",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "filter.duration-secs",
			Usage:      "duration_secs greater or equal for filtering room recordings.",
			InnerField: "duration_secs",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.participant-id",
			Usage:      "participant_id for filtering room recordings.",
			InnerField: "participant_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.room-id",
			Usage:      "room_id for filtering room recordings.",
			InnerField: "room_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.session-id",
			Usage:      "session_id for filtering room recordings.",
			InnerField: "session_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.status",
			Usage:      "status for filtering room recordings.",
			InnerField: "status",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.type",
			Usage:      "type for filtering room recordings.",
			InnerField: "type",
		},
	},
})

func handleRoomRecordingsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("room-recording-id") && len(unusedArgs) > 0 {
		cmd.Set("room-recording-id", unusedArgs[0])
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
	_, err = client.RoomRecordings.Get(ctx, cmd.Value("room-recording-id").(string), options...)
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
		Title:          "room-recordings retrieve",
		Transform:      transform,
	})
}

func handleRoomRecordingsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.RoomRecordingListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.RoomRecordings.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "room-recordings list",
			Transform:      transform,
		})
	} else {
		iter := client.RoomRecordings.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "room-recordings list",
			Transform:      transform,
		})
	}
}

func handleRoomRecordingsDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("room-recording-id") && len(unusedArgs) > 0 {
		cmd.Set("room-recording-id", unusedArgs[0])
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

	return client.RoomRecordings.Delete(ctx, cmd.Value("room-recording-id").(string), options...)
}

func handleRoomRecordingsDeleteBulk(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.RoomRecordingDeleteBulkParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.RoomRecordings.DeleteBulk(ctx, params, options...)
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
		Title:          "room-recordings delete-bulk",
		Transform:      transform,
	})
}
