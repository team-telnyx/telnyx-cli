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

var iamGuardrailStatementsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Adds one statement to the organization's guardrail. A statement has an effect,\n`allow` unless it says `deny`, and a list of actions: exact action IDs,\nwildcards such as `number.*`, or `*`. Every entry must match the catalog. Start\nwith an allow of `*` and add denies.",
	Description: "Adds one statement to the organization's guardrail. A statement has an effect,\n`allow` unless it says `deny`, and a list of actions: exact action IDs,\nwildcards such as `number.*`, or `*`. Every entry must match the catalog. Start\nwith an allow of `*` and add denies.\n\nWhile the organization has enabled IAM, every request in it must pass the\nguardrail, the organization owner's included: a guardrail statement must allow\nthe request's action, and none may deny it. The seven actions a signed-in user\nalways keeps are exempt, except for the owner. An organization without\nstatements has no guardrail. The guardrail only takes away: it never allows more\nthan roles and API key scopes allow. A request sent into a managed organization\nwith `X-Managed-Account-Id` must pass the managed organization's guardrail\ninstead of the sender's own, when the managed organization has enabled IAM,\nwhether or not the sender's organization has. The sender's own guardrail still\ndecides `managed_account.impersonate`.\n\nA change that would leave the guardrail not allowing `iam_guardrail.update`\nanswers `422`, so the first statement must allow it, for example with an allow\nof `*`.\n\nIts action is `iam_guardrail.update`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]string]{
			Name:     "action",
			Usage:    "Exact action IDs from `GET /v2/iam/actions`, wildcards such as `number.*`, which covers every action ID that starts with `number.`, or `*`, which covers every action. Every entry must match the catalog. Duplicates are removed.",
			Required: true,
			BodyPath: "actions",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "conditions",
			BodyPath: "conditions",
		},
		&requestflag.Flag[string]{
			Name:     "effect",
			Usage:    "Whether the statement allows or denies its actions.",
			Default:  "allow",
			BodyPath: "effect",
		},
	},
	Action:          handleIamGuardrailStatementsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"conditions": {
		&requestflag.InnerFlag[any]{
			Name:       "conditions.auth-methods",
			Usage:      "Methods matching the statement. Null or omission means unconditional; unknown condition fields are ignored.",
			InnerField: "auth_methods",
		},
	},
})

var iamGuardrailStatementsUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:        "update",
	Usage:       "Replaces a guardrail statement's effect and actions. Both are required.",
	Description: "Replaces a guardrail statement's effect and actions. Both are required.\n\nA change that would leave the guardrail not allowing `iam_guardrail.update`\nanswers `422`, so the first statement must allow it, for example with an allow\nof `*`.\n\nIts action is `iam_guardrail.update`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "statement-id",
			Required:  true,
			PathParam: "statement_id",
		},
		&requestflag.Flag[[]string]{
			Name:     "action",
			Usage:    "Exact action IDs from `GET /v2/iam/actions`, wildcards such as `number.*`, which covers every action ID that starts with `number.`, or `*`, which covers every action. Every entry must match the catalog. Duplicates are removed.",
			Required: true,
			BodyPath: "actions",
		},
		&requestflag.Flag[string]{
			Name:     "effect",
			Usage:    "Whether the statement allows or denies its actions.",
			Required: true,
			BodyPath: "effect",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "conditions",
			BodyPath: "conditions",
		},
	},
	Action:          handleIamGuardrailStatementsUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"conditions": {
		&requestflag.InnerFlag[any]{
			Name:       "conditions.auth-methods",
			Usage:      "Methods matching the statement. Null or omission means unconditional; unknown condition fields are ignored.",
			InnerField: "auth_methods",
		},
	},
})

var iamGuardrailStatementsList = cli.Command{
	Name:        "list",
	Usage:       "Lists the statements of the organization's guardrail, oldest first. An\norganization without statements has no guardrail.",
	Description: "Lists the statements of the organization's guardrail, oldest first. An\norganization without statements has no guardrail.\n\nIts action is `iam_guardrail.read`.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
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
	Action:          handleIamGuardrailStatementsList,
	HideHelpCommand: true,
}

var iamGuardrailStatementsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Deletes one statement from the organization's guardrail. A guardrail left\nwithout statements has no effect.",
	Description: "Deletes one statement from the organization's guardrail. A guardrail left\nwithout statements has no effect.\n\nA change that would leave the guardrail not allowing `iam_guardrail.update`\nanswers `422`, so the first statement must allow it, for example with an allow\nof `*`.\n\nIts action is `iam_guardrail.update`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "statement-id",
			Required:  true,
			PathParam: "statement_id",
		},
	},
	Action:          handleIamGuardrailStatementsDelete,
	HideHelpCommand: true,
}

func handleIamGuardrailStatementsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamGuardrailStatementNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.Guardrail.Statements.New(ctx, params, options...)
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
		Title:          "iam:guardrail:statements create",
		Transform:      transform,
	})
}

func handleIamGuardrailStatementsUpdate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamGuardrailStatementUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.Guardrail.Statements.Update(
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
		Title:          "iam:guardrail:statements update",
		Transform:      transform,
	})
}

func handleIamGuardrailStatementsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamGuardrailStatementListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Iam.Guardrail.Statements.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "iam:guardrail:statements list",
			Transform:      transform,
		})
	} else {
		iter := client.Iam.Guardrail.Statements.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "iam:guardrail:statements list",
			Transform:      transform,
		})
	}
}

func handleIamGuardrailStatementsDelete(ctx context.Context, cmd *cli.Command) error {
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

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.Guardrail.Statements.Delete(ctx, cmd.Value("statement-id").(string), options...)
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
		Title:          "iam:guardrail:statements delete",
		Transform:      transform,
	})
}
