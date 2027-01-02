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

var aiMissionsMcpServersCreateMcpServer = cli.Command{
	Name:        "create-mcp-server",
	Usage:       "Adds an MCP server to the specified mission, making the server's tools available\nto agents during runs of this mission.",
	Description: "Adds an MCP server to the specified mission, making the server's tools available\nto agents during runs of this mission.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "mission-id",
			Required:  true,
			PathParam: "mission_id",
		},
	},
	Action:          handleAIMissionsMcpServersCreateMcpServer,
	HideHelpCommand: true,
}

var aiMissionsMcpServersDeleteMcpServer = cli.Command{
	Name:        "delete-mcp-server",
	Usage:       "Removes the specified MCP server from the mission, revoking agent access to its\ntools in subsequent runs.",
	Description: "Removes the specified MCP server from the mission, revoking agent access to its\ntools in subsequent runs.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "mission-id",
			Required:  true,
			PathParam: "mission_id",
		},
		&requestflag.Flag[string]{
			Name:      "mcp-server-id",
			Required:  true,
			PathParam: "mcp_server_id",
		},
	},
	Action:          handleAIMissionsMcpServersDeleteMcpServer,
	HideHelpCommand: true,
}

var aiMissionsMcpServersGetMcpServer = cli.Command{
	Name:        "get-mcp-server",
	Usage:       "Returns the configuration of a single MCP server attached to the specified\nmission.",
	Description: "Returns the configuration of a single MCP server attached to the specified\nmission.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "mission-id",
			Required:  true,
			PathParam: "mission_id",
		},
		&requestflag.Flag[string]{
			Name:      "mcp-server-id",
			Required:  true,
			PathParam: "mcp_server_id",
		},
	},
	Action:          handleAIMissionsMcpServersGetMcpServer,
	HideHelpCommand: true,
}

var aiMissionsMcpServersListMcpServers = cli.Command{
	Name:        "list-mcp-servers",
	Usage:       "Returns the MCP servers configured on the specified mission. MCP servers expose\nexternal tools and data sources agents can use during runs.",
	Description: "Returns the MCP servers configured on the specified mission. MCP servers expose\nexternal tools and data sources agents can use during runs.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "mission-id",
			Required:  true,
			PathParam: "mission_id",
		},
	},
	Action:          handleAIMissionsMcpServersListMcpServers,
	HideHelpCommand: true,
}

var aiMissionsMcpServersUpdateMcpServer = cli.Command{
	Name:        "update-mcp-server",
	Usage:       "Replaces the configuration of the specified MCP server on this mission.",
	Description: "Replaces the configuration of the specified MCP server on this mission.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "mission-id",
			Required:  true,
			PathParam: "mission_id",
		},
		&requestflag.Flag[string]{
			Name:      "mcp-server-id",
			Required:  true,
			PathParam: "mcp_server_id",
		},
	},
	Action:          handleAIMissionsMcpServersUpdateMcpServer,
	HideHelpCommand: true,
}

func handleAIMissionsMcpServersCreateMcpServer(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.AI.Missions.McpServers.NewMcpServer(ctx, cmd.Value("mission-id").(string), options...)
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
		Title:          "ai:missions:mcp-servers create-mcp-server",
		Transform:      transform,
	})
}

func handleAIMissionsMcpServersDeleteMcpServer(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("mcp-server-id") && len(unusedArgs) > 0 {
		cmd.Set("mcp-server-id", unusedArgs[0])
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

	params := telnyx.AIMissionMcpServerDeleteMcpServerParams{
		MissionID: cmd.Value("mission-id").(string),
	}

	return client.AI.Missions.McpServers.DeleteMcpServer(
		ctx,
		cmd.Value("mcp-server-id").(string),
		params,
		options...,
	)
}

func handleAIMissionsMcpServersGetMcpServer(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("mcp-server-id") && len(unusedArgs) > 0 {
		cmd.Set("mcp-server-id", unusedArgs[0])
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

	params := telnyx.AIMissionMcpServerGetMcpServerParams{
		MissionID: cmd.Value("mission-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Missions.McpServers.GetMcpServer(
		ctx,
		cmd.Value("mcp-server-id").(string),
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
		Title:          "ai:missions:mcp-servers get-mcp-server",
		Transform:      transform,
	})
}

func handleAIMissionsMcpServersListMcpServers(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.AI.Missions.McpServers.ListMcpServers(ctx, cmd.Value("mission-id").(string), options...)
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
		Title:          "ai:missions:mcp-servers list-mcp-servers",
		Transform:      transform,
	})
}

func handleAIMissionsMcpServersUpdateMcpServer(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("mcp-server-id") && len(unusedArgs) > 0 {
		cmd.Set("mcp-server-id", unusedArgs[0])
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

	params := telnyx.AIMissionMcpServerUpdateMcpServerParams{
		MissionID: cmd.Value("mission-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Missions.McpServers.UpdateMcpServer(
		ctx,
		cmd.Value("mcp-server-id").(string),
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
		Title:          "ai:missions:mcp-servers update-mcp-server",
		Transform:      transform,
	})
}
