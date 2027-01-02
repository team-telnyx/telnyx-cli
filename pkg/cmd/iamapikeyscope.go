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

var iamAPIKeysScopesCreate = cli.Command{
	Name:        "create",
	Usage:       "Adds one scope statement to an API key of any user of the organization, the\nowner's own keys included. A scope narrows what the key may do and never adds to\nit. A request with the key needs an allow from the user's roles and an allow\nfrom the scope, and a deny in the scope refuses its actions. For the\norganization owner, who holds no roles, the scope alone narrows the key.",
	Description: "Adds one scope statement to an API key of any user of the organization, the\nowner's own keys included. A scope narrows what the key may do and never adds to\nit. A request with the key needs an allow from the user's roles and an allow\nfrom the scope, and a deny in the scope refuses its actions. For the\norganization owner, who holds no roles, the scope alone narrows the key.\n\nA scope statement has an effect, `allow` unless it says `deny`, and a list of\nactions: exact action IDs, wildcards such as `number_order.*`, or `*`. Scopes\napply only while the organization has enabled IAM. While IAM is disabled, a\nscoped key does whatever its user may do. A change applies to new requests\nwithin five seconds.\n\nIts action is `organization_api_keys.update`. The organization owner can always\ncall this endpoint. Once the organization has enabled IAM, so can a user whose\nroles allow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]string]{
			Name:     "action",
			Usage:    "Exact action IDs from `GET /v2/iam/actions`, wildcards such as `number_order.*`, which covers every action ID that starts with `number_order.`, or `*`, which covers every action. Every entry must match the catalog. Duplicates are removed.",
			Required: true,
			BodyPath: "actions",
		},
		&requestflag.Flag[string]{
			Name:     "effect",
			Usage:    "Whether the statement allows or denies its actions to the key.",
			Default:  "allow",
			BodyPath: "effect",
		},
	},
	Action:          handleIamAPIKeysScopesCreate,
	HideHelpCommand: true,
}

var iamAPIKeysScopesUpdate = cli.Command{
	Name:        "update",
	Usage:       "Replaces a scope statement's effect and actions. Both are required. A change\napplies to new requests within five seconds.",
	Description: "Replaces a scope statement's effect and actions. Both are required. A change\napplies to new requests within five seconds.\n\nIts action is `organization_api_keys.update`. The organization owner can always\ncall this endpoint. Once the organization has enabled IAM, so can a user whose\nroles allow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "scope-id",
			Required:  true,
			PathParam: "scope_id",
		},
		&requestflag.Flag[[]string]{
			Name:     "action",
			Usage:    "Exact action IDs from `GET /v2/iam/actions`, wildcards such as `number_order.*`, which covers every action ID that starts with `number_order.`, or `*`, which covers every action. Every entry must match the catalog. Duplicates are removed.",
			Required: true,
			BodyPath: "actions",
		},
		&requestflag.Flag[string]{
			Name:     "effect",
			Usage:    "Whether the statement allows or denies its actions to the key.",
			Required: true,
			BodyPath: "effect",
		},
	},
	Action:          handleIamAPIKeysScopesUpdate,
	HideHelpCommand: true,
}

var iamAPIKeysScopesList = cli.Command{
	Name:        "list",
	Usage:       "Lists the scope statements of an API key, oldest first. A key without scope\nstatements may do everything its user may do.",
	Description: "Lists the scope statements of an API key, oldest first. A key without scope\nstatements may do everything its user may do.\n\nIts action is `organization_api_keys.read`. The organization owner can always\ncall this endpoint. Once the organization has enabled IAM, so can a user whose\nroles allow the action. Service account tokens get `403`.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "The page to return, counting from 1.",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "The number of results per page.",
			Default:   25,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleIamAPIKeysScopesList,
	HideHelpCommand: true,
}

var iamAPIKeysScopesDelete = cli.Command{
	Name:        "delete",
	Usage:       "Deletes one scope statement. A key left without scope statements is no longer\nnarrowed.",
	Description: "Deletes one scope statement. A key left without scope statements is no longer\nnarrowed.\n\nIts action is `organization_api_keys.update`. The organization owner can always\ncall this endpoint. Once the organization has enabled IAM, so can a user whose\nroles allow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "scope-id",
			Required:  true,
			PathParam: "scope_id",
		},
	},
	Action:          handleIamAPIKeysScopesDelete,
	HideHelpCommand: true,
}

func handleIamAPIKeysScopesCreate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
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

	params := telnyx.IamAPIKeyScopeNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.APIKeys.Scopes.New(
		ctx,
		cmd.Value("id").(string),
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
		Title:          "iam:api-keys:scopes create",
		Transform:      transform,
	})
}

func handleIamAPIKeysScopesUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("scope-id") && len(unusedArgs) > 0 {
		cmd.Set("scope-id", unusedArgs[0])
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

	params := telnyx.IamAPIKeyScopeUpdateParams{
		ID: cmd.Value("id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.APIKeys.Scopes.Update(
		ctx,
		cmd.Value("scope-id").(string),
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
		Title:          "iam:api-keys:scopes update",
		Transform:      transform,
	})
}

func handleIamAPIKeysScopesList(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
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

	params := telnyx.IamAPIKeyScopeListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Iam.APIKeys.Scopes.List(
			ctx,
			cmd.Value("id").(string),
			params,
			options...,
		)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "iam:api-keys:scopes list",
			Transform:      transform,
		})
	} else {
		iter := client.Iam.APIKeys.Scopes.ListAutoPaging(
			ctx,
			cmd.Value("id").(string),
			params,
			options...,
		)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "iam:api-keys:scopes list",
			Transform:      transform,
		})
	}
}

func handleIamAPIKeysScopesDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("scope-id") && len(unusedArgs) > 0 {
		cmd.Set("scope-id", unusedArgs[0])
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

	params := telnyx.IamAPIKeyScopeDeleteParams{
		ID: cmd.Value("id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.APIKeys.Scopes.Delete(
		ctx,
		cmd.Value("scope-id").(string),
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
		Title:          "iam:api-keys:scopes delete",
		Transform:      transform,
	})
}
