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

var iamRolesStatementsCreate = cli.Command{
	Name:    "create",
	Usage:   "Adds one statement to a role. A statement has an effect, `allow` unless it says\n`deny`, and a list of actions: exact action IDs, wildcards such as\n`number_order.*`, or `*`. Every entry must match the catalog, and there is no\nupper limit on the number of entries. A role can hold both an allow and a deny,\nsuch as an allow of `number.*` and a deny of `number.delete`. A change applies\nto new requests within five seconds.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "role-id",
			Required:  true,
			PathParam: "role_id",
		},
		&requestflag.Flag[[]string]{
			Name:     "action",
			Usage:    "Exact action IDs from `GET /v2/iam/actions`, wildcards such as `number_order.*`, which covers every action ID that starts with `number_order.`, or `*`, which covers every action. Every entry must match the catalog. Duplicates are removed.",
			Required: true,
			BodyPath: "actions",
		},
		&requestflag.Flag[string]{
			Name:     "effect",
			Usage:    "Whether the statement allows or denies its actions.",
			Default:  "allow",
			BodyPath: "effect",
		},
	},
	Action:          handleIamRolesStatementsCreate,
	HideHelpCommand: true,
}

var iamRolesStatementsUpdate = cli.Command{
	Name:    "update",
	Usage:   "Replaces a statement's effect and actions. Both are required. A change applies\nto new requests within five seconds.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "role-id",
			Required:  true,
			PathParam: "role_id",
		},
		&requestflag.Flag[string]{
			Name:      "statement-id",
			Required:  true,
			PathParam: "statement_id",
		},
		&requestflag.Flag[[]string]{
			Name:     "action",
			Usage:    "Exact action IDs from `GET /v2/iam/actions`, wildcards such as `number_order.*`, which covers every action ID that starts with `number_order.`, or `*`, which covers every action. Every entry must match the catalog. Duplicates are removed.",
			Required: true,
			BodyPath: "actions",
		},
		&requestflag.Flag[string]{
			Name:     "effect",
			Usage:    "Whether the statement allows or denies its actions.",
			Required: true,
			BodyPath: "effect",
		},
	},
	Action:          handleIamRolesStatementsUpdate,
	HideHelpCommand: true,
}

var iamRolesStatementsList = cli.Command{
	Name:    "list",
	Usage:   "Lists a role's statements, oldest first.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "role-id",
			Required:  true,
			PathParam: "role_id",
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
	Action:          handleIamRolesStatementsList,
	HideHelpCommand: true,
}

var iamRolesStatementsDelete = cli.Command{
	Name:    "delete",
	Usage:   "Deletes one statement from a role. A role without statements allows nothing.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "role-id",
			Required:  true,
			PathParam: "role_id",
		},
		&requestflag.Flag[string]{
			Name:      "statement-id",
			Required:  true,
			PathParam: "statement_id",
		},
	},
	Action:          handleIamRolesStatementsDelete,
	HideHelpCommand: true,
}

func handleIamRolesStatementsCreate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("role-id") && len(unusedArgs) > 0 {
		cmd.Set("role-id", unusedArgs[0])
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

	params := telnyx.IamRoleStatementNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.Roles.Statements.New(
		ctx,
		cmd.Value("role-id").(string),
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
		Title:          "iam:roles:statements create",
		Transform:      transform,
	})
}

func handleIamRolesStatementsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("statement-id") && len(unusedArgs) > 0 {
		cmd.Set("statement-id", unusedArgs[0])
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

	params := telnyx.IamRoleStatementUpdateParams{
		RoleID: cmd.Value("role-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.Roles.Statements.Update(
		ctx,
		cmd.Value("statement-id").(string),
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
		Title:          "iam:roles:statements update",
		Transform:      transform,
	})
}

func handleIamRolesStatementsList(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("role-id") && len(unusedArgs) > 0 {
		cmd.Set("role-id", unusedArgs[0])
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

	params := telnyx.IamRoleStatementListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Iam.Roles.Statements.List(
			ctx,
			cmd.Value("role-id").(string),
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
			Title:          "iam:roles:statements list",
			Transform:      transform,
		})
	} else {
		iter := client.Iam.Roles.Statements.ListAutoPaging(
			ctx,
			cmd.Value("role-id").(string),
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
			Title:          "iam:roles:statements list",
			Transform:      transform,
		})
	}
}

func handleIamRolesStatementsDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("statement-id") && len(unusedArgs) > 0 {
		cmd.Set("statement-id", unusedArgs[0])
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

	params := telnyx.IamRoleStatementDeleteParams{
		RoleID: cmd.Value("role-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.Roles.Statements.Delete(
		ctx,
		cmd.Value("statement-id").(string),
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
		Title:          "iam:roles:statements delete",
		Transform:      transform,
	})
}
