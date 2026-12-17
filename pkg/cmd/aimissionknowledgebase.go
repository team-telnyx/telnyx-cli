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

var aiMissionsKnowledgeBasesCreateKnowledgeBase = cli.Command{
	Name:        "create-knowledge-base",
	Usage:       "Create a new knowledge base for a mission",
	Description: "Create a new knowledge base for a mission",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "mission-id",
			Required:  true,
			PathParam: "mission_id",
		},
	},
	Action:          handleAIMissionsKnowledgeBasesCreateKnowledgeBase,
	HideHelpCommand: true,
}

var aiMissionsKnowledgeBasesDeleteKnowledgeBase = cli.Command{
	Name:        "delete-knowledge-base",
	Usage:       "Detaches the specified knowledge base from the mission so its content is no\nlonger available to agents in subsequent runs.",
	Description: "Detaches the specified knowledge base from the mission so its content is no\nlonger available to agents in subsequent runs.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "mission-id",
			Required:  true,
			PathParam: "mission_id",
		},
		&requestflag.Flag[string]{
			Name:      "knowledge-base-id",
			Required:  true,
			PathParam: "knowledge_base_id",
		},
	},
	Action:          handleAIMissionsKnowledgeBasesDeleteKnowledgeBase,
	HideHelpCommand: true,
}

var aiMissionsKnowledgeBasesGetKnowledgeBase = cli.Command{
	Name:        "get-knowledge-base",
	Usage:       "Returns the details of a single knowledge base attached to the specified\nmission.",
	Description: "Returns the details of a single knowledge base attached to the specified\nmission.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "mission-id",
			Required:  true,
			PathParam: "mission_id",
		},
		&requestflag.Flag[string]{
			Name:      "knowledge-base-id",
			Required:  true,
			PathParam: "knowledge_base_id",
		},
	},
	Action:          handleAIMissionsKnowledgeBasesGetKnowledgeBase,
	HideHelpCommand: true,
}

var aiMissionsKnowledgeBasesListKnowledgeBases = cli.Command{
	Name:        "list-knowledge-bases",
	Usage:       "Returns the knowledge bases attached to the specified mission. Knowledge bases\nprovide reference content agents can draw on during runs.",
	Description: "Returns the knowledge bases attached to the specified mission. Knowledge bases\nprovide reference content agents can draw on during runs.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "mission-id",
			Required:  true,
			PathParam: "mission_id",
		},
	},
	Action:          handleAIMissionsKnowledgeBasesListKnowledgeBases,
	HideHelpCommand: true,
}

var aiMissionsKnowledgeBasesUpdateKnowledgeBase = cli.Command{
	Name:        "update-knowledge-base",
	Usage:       "Replaces the definition of the specified knowledge base on this mission.",
	Description: "Replaces the definition of the specified knowledge base on this mission.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "mission-id",
			Required:  true,
			PathParam: "mission_id",
		},
		&requestflag.Flag[string]{
			Name:      "knowledge-base-id",
			Required:  true,
			PathParam: "knowledge_base_id",
		},
	},
	Action:          handleAIMissionsKnowledgeBasesUpdateKnowledgeBase,
	HideHelpCommand: true,
}

func handleAIMissionsKnowledgeBasesCreateKnowledgeBase(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("mission-id") && len(unusedArgs) > 0 {
		cmd.Set("mission-id", unusedArgs[0])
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
	_, err = client.AI.Missions.KnowledgeBases.NewKnowledgeBase(ctx, cmd.Value("mission-id").(string), options...)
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
		Title:          "ai:missions:knowledge-bases create-knowledge-base",
		Transform:      transform,
	})
}

func handleAIMissionsKnowledgeBasesDeleteKnowledgeBase(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("knowledge-base-id") && len(unusedArgs) > 0 {
		cmd.Set("knowledge-base-id", unusedArgs[0])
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

	params := telnyx.AIMissionKnowledgeBaseDeleteKnowledgeBaseParams{
		MissionID: cmd.Value("mission-id").(string),
	}

	return client.AI.Missions.KnowledgeBases.DeleteKnowledgeBase(
		ctx,
		cmd.Value("knowledge-base-id").(string),
		params,
		options...,
	)
}

func handleAIMissionsKnowledgeBasesGetKnowledgeBase(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("knowledge-base-id") && len(unusedArgs) > 0 {
		cmd.Set("knowledge-base-id", unusedArgs[0])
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

	params := telnyx.AIMissionKnowledgeBaseGetKnowledgeBaseParams{
		MissionID: cmd.Value("mission-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Missions.KnowledgeBases.GetKnowledgeBase(
		ctx,
		cmd.Value("knowledge-base-id").(string),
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
		Title:          "ai:missions:knowledge-bases get-knowledge-base",
		Transform:      transform,
	})
}

func handleAIMissionsKnowledgeBasesListKnowledgeBases(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("mission-id") && len(unusedArgs) > 0 {
		cmd.Set("mission-id", unusedArgs[0])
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
	_, err = client.AI.Missions.KnowledgeBases.ListKnowledgeBases(ctx, cmd.Value("mission-id").(string), options...)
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
		Title:          "ai:missions:knowledge-bases list-knowledge-bases",
		Transform:      transform,
	})
}

func handleAIMissionsKnowledgeBasesUpdateKnowledgeBase(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("knowledge-base-id") && len(unusedArgs) > 0 {
		cmd.Set("knowledge-base-id", unusedArgs[0])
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

	params := telnyx.AIMissionKnowledgeBaseUpdateKnowledgeBaseParams{
		MissionID: cmd.Value("mission-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Missions.KnowledgeBases.UpdateKnowledgeBase(
		ctx,
		cmd.Value("knowledge-base-id").(string),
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
		Title:          "ai:missions:knowledge-bases update-knowledge-base",
		Transform:      transform,
	})
}
