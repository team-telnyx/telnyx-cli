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

var aiMcpServersCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Creates a new MCP server configuration on your account and returns the created\nserver.",
	Description: "Creates a new MCP server configuration on your account and returns the created\nserver.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "name",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[string]{
			Name:     "type",
			Required: true,
			BodyPath: "type",
		},
		&requestflag.Flag[string]{
			Name:     "url",
			Required: true,
			BodyPath: "url",
		},
		&requestflag.Flag[any]{
			Name:     "allowed-tool",
			BodyPath: "allowed_tools",
		},
		&requestflag.Flag[*string]{
			Name:     "api-key-ref",
			BodyPath: "api_key_ref",
		},
		&requestflag.Flag[any]{
			Name:     "store-fields-as-variable",
			Usage:    "Store fields of this server's tool results as dynamic variables, like a webhook tool's `store_fields_as_variables`. Each entry names the MCP tool, the dynamic variable, and a dot-separated path into the tool's JSON result (read from its text content). A missing path or a non-JSON result leaves the variable unset; the tool result the assistant receives is unchanged. Variable names starting with `telnyx_` are reserved. Applies to voice conversations.",
			BodyPath: "store_fields_as_variables",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAIMcpServersCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"store-fields-as-variable": {
		&requestflag.InnerFlag[string]{
			Name:                  "store-fields-as-variable.name",
			Usage:                 "Dynamic variable to store the value in. Letters, digits, `.`, `_` and `-` only; must not start with `telnyx_`.",
			InnerField:            "name",
			OuterIsArrayOfObjects: true,
		},
		&requestflag.InnerFlag[string]{
			Name:                  "store-fields-as-variable.tool-name",
			Usage:                 "Name of the MCP tool whose result the field is read from.",
			InnerField:            "tool_name",
			OuterIsArrayOfObjects: true,
		},
		&requestflag.InnerFlag[string]{
			Name:                  "store-fields-as-variable.value-path",
			Usage:                 "Dot-separated path into the tool's JSON result. A numeric segment indexes an array, e.g. `orders.0.id`.",
			InnerField:            "value_path",
			OuterIsArrayOfObjects: true,
		},
	},
})

var aiMcpServersRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Retrieve details for a specific MCP server.",
	Description: "Retrieve details for a specific MCP server.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "mcp-server-id",
			Required:  true,
			PathParam: "mcp_server_id",
		},
	},
	Action:          handleAIMcpServersRetrieve,
	HideHelpCommand: true,
}

var aiMcpServersUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:        "update",
	Usage:       "Updates the specified MCP server's configuration and returns the updated server.",
	Description: "Updates the specified MCP server's configuration and returns the updated server.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "mcp-server-id",
			Required:  true,
			PathParam: "mcp_server_id",
		},
		&requestflag.Flag[string]{
			Name:     "id",
			BodyPath: "id",
		},
		&requestflag.Flag[any]{
			Name:     "allowed-tool",
			BodyPath: "allowed_tools",
		},
		&requestflag.Flag[*string]{
			Name:     "api-key-ref",
			BodyPath: "api_key_ref",
		},
		&requestflag.Flag[any]{
			Name:     "created-at",
			BodyPath: "created_at",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			BodyPath: "name",
		},
		&requestflag.Flag[any]{
			Name:     "store-fields-as-variable",
			Usage:    "Store fields of this server's tool results as dynamic variables, like a webhook tool's `store_fields_as_variables`. Each entry names the MCP tool, the dynamic variable, and a dot-separated path into the tool's JSON result (read from its text content). A missing path or a non-JSON result leaves the variable unset; the tool result the assistant receives is unchanged. Variable names starting with `telnyx_` are reserved. Applies to voice conversations.",
			BodyPath: "store_fields_as_variables",
		},
		&requestflag.Flag[string]{
			Name:     "type",
			BodyPath: "type",
		},
		&requestflag.Flag[string]{
			Name:     "url",
			BodyPath: "url",
		},
	},
	Action:          handleAIMcpServersUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"store-fields-as-variable": {
		&requestflag.InnerFlag[string]{
			Name:                  "store-fields-as-variable.name",
			Usage:                 "Dynamic variable to store the value in. Letters, digits, `.`, `_` and `-` only; must not start with `telnyx_`.",
			InnerField:            "name",
			OuterIsArrayOfObjects: true,
		},
		&requestflag.InnerFlag[string]{
			Name:                  "store-fields-as-variable.tool-name",
			Usage:                 "Name of the MCP tool whose result the field is read from.",
			InnerField:            "tool_name",
			OuterIsArrayOfObjects: true,
		},
		&requestflag.InnerFlag[string]{
			Name:                  "store-fields-as-variable.value-path",
			Usage:                 "Dot-separated path into the tool's JSON result. A numeric segment indexes an array, e.g. `orders.0.id`.",
			InnerField:            "value_path",
			OuterIsArrayOfObjects: true,
		},
	},
})

var aiMcpServersList = cli.Command{
	Name:        "list",
	Usage:       "Returns a paginated list of the MCP servers configured on your account, with\noptional filtering by type or URL.",
	Description: "Returns a paginated list of the MCP servers configured on your account, with\noptional filtering by type or URL.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "Page number to retrieve (1-based).",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "Number of items to return per page.",
			Default:   20,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[string]{
			Name:      "type",
			Usage:     "Filter results by type.",
			QueryPath: "type",
		},
		&requestflag.Flag[string]{
			Name:      "url",
			Usage:     "Filter results by url.",
			QueryPath: "url",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleAIMcpServersList,
	HideHelpCommand: true,
}

var aiMcpServersDelete = cli.Command{
	Name:        "delete",
	Usage:       "Permanently deletes the specified MCP server configuration from your account.",
	Description: "Permanently deletes the specified MCP server configuration from your account.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "mcp-server-id",
			Required:  true,
			PathParam: "mcp_server_id",
		},
	},
	Action:          handleAIMcpServersDelete,
	HideHelpCommand: true,
}

func handleAIMcpServersCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIMcpServerNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.McpServers.New(ctx, params, options...)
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
		Title:          "ai:mcp-servers create",
		Transform:      transform,
	})
}

func handleAIMcpServersRetrieve(ctx context.Context, cmd *cli.Command) error {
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

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.McpServers.Get(ctx, cmd.Value("mcp-server-id").(string), options...)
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
		Title:          "ai:mcp-servers retrieve",
		Transform:      transform,
	})
}

func handleAIMcpServersUpdate(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.AIMcpServerUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.McpServers.Update(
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
		Title:          "ai:mcp-servers update",
		Transform:      transform,
	})
}

func handleAIMcpServersList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIMcpServerListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.AI.McpServers.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:mcp-servers list",
			Transform:      transform,
		})
	} else {
		iter := client.AI.McpServers.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:mcp-servers list",
			Transform:      transform,
		})
	}
}

func handleAIMcpServersDelete(ctx context.Context, cmd *cli.Command) error {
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

	return client.AI.McpServers.Delete(ctx, cmd.Value("mcp-server-id").(string), options...)
}
