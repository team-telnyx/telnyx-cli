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

var roomsSessionsActionsEnd = cli.Command{
	Name:        "end",
	Usage:       "Note: this will also kick all participants currently present in the room",
	Description: "Note: this will also kick all participants currently present in the room",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "room-session-id",
			Required:  true,
			PathParam: "room_session_id",
		},
	},
	Action:          handleRoomsSessionsActionsEnd,
	HideHelpCommand: true,
}

var roomsSessionsActionsKick = cli.Command{
	Name:        "kick",
	Usage:       "Removes the selected participants from the specified room session. Apply the\naction to a list of participant IDs or to `all`, with optional participant IDs\nexcluded from the action.",
	Description: "Removes the selected participants from the specified room session. Apply the\naction to a list of participant IDs or to `all`, with optional participant IDs\nexcluded from the action.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "room-session-id",
			Required:  true,
			PathParam: "room_session_id",
		},
		&requestflag.Flag[[]string]{
			Name:     "exclude",
			Usage:    "List of participant id to exclude from the action.",
			BodyPath: "exclude",
		},
		&requestflag.Flag[any]{
			Name:     "participants",
			Usage:    `Either a list of participant id to perform the action on, or the keyword "all" to perform the action on all participant.`,
			BodyPath: "participants",
		},
	},
	Action:          handleRoomsSessionsActionsKick,
	HideHelpCommand: true,
}

var roomsSessionsActionsMute = cli.Command{
	Name:        "mute",
	Usage:       "Mutes the selected participants in the specified room session. Apply the action\nto a list of participant IDs or to `all`, with optional participant IDs excluded\nfrom the action.",
	Description: "Mutes the selected participants in the specified room session. Apply the action\nto a list of participant IDs or to `all`, with optional participant IDs excluded\nfrom the action.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "room-session-id",
			Required:  true,
			PathParam: "room_session_id",
		},
		&requestflag.Flag[[]string]{
			Name:     "exclude",
			Usage:    "List of participant id to exclude from the action.",
			BodyPath: "exclude",
		},
		&requestflag.Flag[any]{
			Name:     "participants",
			Usage:    `Either a list of participant id to perform the action on, or the keyword "all" to perform the action on all participant.`,
			BodyPath: "participants",
		},
	},
	Action:          handleRoomsSessionsActionsMute,
	HideHelpCommand: true,
}

var roomsSessionsActionsUnmute = cli.Command{
	Name:        "unmute",
	Usage:       "Unmutes the selected participants in the specified room session. Apply the\naction to a list of participant IDs or to `all`, with optional participant IDs\nexcluded from the action.",
	Description: "Unmutes the selected participants in the specified room session. Apply the\naction to a list of participant IDs or to `all`, with optional participant IDs\nexcluded from the action.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "room-session-id",
			Required:  true,
			PathParam: "room_session_id",
		},
		&requestflag.Flag[[]string]{
			Name:     "exclude",
			Usage:    "List of participant id to exclude from the action.",
			BodyPath: "exclude",
		},
		&requestflag.Flag[any]{
			Name:     "participants",
			Usage:    `Either a list of participant id to perform the action on, or the keyword "all" to perform the action on all participant.`,
			BodyPath: "participants",
		},
	},
	Action:          handleRoomsSessionsActionsUnmute,
	HideHelpCommand: true,
}

func handleRoomsSessionsActionsEnd(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("room-session-id") && len(unusedArgs) > 0 {
		cmd.Set("room-session-id", unusedArgs[0])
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
	_, err = client.Rooms.Sessions.Actions.End(ctx, cmd.Value("room-session-id").(string), options...)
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
		Title:          "rooms:sessions:actions end",
		Transform:      transform,
	})
}

func handleRoomsSessionsActionsKick(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("room-session-id") && len(unusedArgs) > 0 {
		cmd.Set("room-session-id", unusedArgs[0])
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

	params := telnyx.RoomSessionActionKickParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Rooms.Sessions.Actions.Kick(
		ctx,
		cmd.Value("room-session-id").(string),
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
		Title:          "rooms:sessions:actions kick",
		Transform:      transform,
	})
}

func handleRoomsSessionsActionsMute(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("room-session-id") && len(unusedArgs) > 0 {
		cmd.Set("room-session-id", unusedArgs[0])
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

	params := telnyx.RoomSessionActionMuteParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Rooms.Sessions.Actions.Mute(
		ctx,
		cmd.Value("room-session-id").(string),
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
		Title:          "rooms:sessions:actions mute",
		Transform:      transform,
	})
}

func handleRoomsSessionsActionsUnmute(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("room-session-id") && len(unusedArgs) > 0 {
		cmd.Set("room-session-id", unusedArgs[0])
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

	params := telnyx.RoomSessionActionUnmuteParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Rooms.Sessions.Actions.Unmute(
		ctx,
		cmd.Value("room-session-id").(string),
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
		Title:          "rooms:sessions:actions unmute",
		Transform:      transform,
	})
}
