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

var aiIntegrationsConnectionsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the details of a single integration connection by its ID.",
	Description: "Returns the details of a single integration connection by its ID.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "user-connection-id",
			Required:  true,
			PathParam: "user_connection_id",
		},
	},
	Action:          handleAIIntegrationsConnectionsRetrieve,
	HideHelpCommand: true,
}

var aiIntegrationsConnectionsList = cli.Command{
	Name:            "list",
	Usage:           "Returns the list of integration connections you have set up, linking your\naccount to third-party services.",
	Description:     "Returns the list of integration connections you have set up, linking your\naccount to third-party services.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleAIIntegrationsConnectionsList,
	HideHelpCommand: true,
}

var aiIntegrationsConnectionsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Delete a specific integration connection.",
	Description: "Delete a specific integration connection.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "user-connection-id",
			Required:  true,
			PathParam: "user_connection_id",
		},
	},
	Action:          handleAIIntegrationsConnectionsDelete,
	HideHelpCommand: true,
}

func handleAIIntegrationsConnectionsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("user-connection-id") && len(unusedArgs) > 0 {
		cmd.Set("user-connection-id", unusedArgs[0])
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
	_, err = client.AI.Integrations.Connections.Get(ctx, cmd.Value("user-connection-id").(string), options...)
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
		Title:          "ai:integrations:connections retrieve",
		Transform:      transform,
	})
}

func handleAIIntegrationsConnectionsList(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.AI.Integrations.Connections.List(ctx, options...)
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
		Title:          "ai:integrations:connections list",
		Transform:      transform,
	})
}

func handleAIIntegrationsConnectionsDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("user-connection-id") && len(unusedArgs) > 0 {
		cmd.Set("user-connection-id", unusedArgs[0])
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

	return client.AI.Integrations.Connections.Delete(ctx, cmd.Value("user-connection-id").(string), options...)
}
