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

var iamServiceAccountsTokensCreate = cli.Command{
	Name:        "create",
	Usage:       "Creates a token for an active service account and returns its value in `token`.\nThe value is shown only in this response, so store it when it is created. The\nworkload sends it as `Authorization: Bearer <token>`. Once the organization has\nenabled IAM, the service account's roles decide each request it sends. A token\nwithout `expires_at` never expires.",
	Description: "Creates a token for an active service account and returns its value in `token`.\nThe value is shown only in this response, so store it when it is created. The\nworkload sends it as `Authorization: Bearer <token>`. Once the organization has\nenabled IAM, the service account's roles decide each request it sends. A token\nwithout `expires_at` never expires.\n\nThis endpoint takes an API key or a Mission Control Portal session, not an OAuth\naccess token.\n\nIts action is `service_account_tokens.create`. The organization owner can always\ncall this endpoint. Once the organization has enabled IAM, so can a user whose\nroles allow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "The token's name, unique among the service account's tokens.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[any]{
			Name:     "expires-at",
			Usage:    "When the token expires, in the future. Leave it out for a token that never expires. When IAM lifetime enforcement applies, creation requires an explicit expiry within service_account_token_rules.max_lifetime_days from creation. Existing tokens are not rewritten.",
			BodyPath: "expires_at",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "Up to 10 labels for grouping and filtering tokens, each up to 150 characters.",
			BodyPath: "tags",
		},
	},
	Action:          handleIamServiceAccountsTokensCreate,
	HideHelpCommand: true,
}

var iamServiceAccountsTokensRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns one token of a service account, without its value.",
	Description: "Returns one token of a service account, without its value.\n\nIts action is `service_account_tokens.read`. The organization owner can always\ncall this endpoint. Once the organization has enabled IAM, so can a user whose\nroles allow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "token-id",
			Required:  true,
			PathParam: "token_id",
		},
	},
	Action:          handleIamServiceAccountsTokensRetrieve,
	HideHelpCommand: true,
}

var iamServiceAccountsTokensUpdate = cli.Command{
	Name:        "update",
	Usage:       "Changes a token's name, its tags, or both. A field left out keeps its value. The\nservice account must be active.",
	Description: "Changes a token's name, its tags, or both. A field left out keeps its value. The\nservice account must be active.\n\nIts action is `service_account_tokens.update`. The organization owner can always\ncall this endpoint. Once the organization has enabled IAM, so can a user whose\nroles allow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "token-id",
			Required:  true,
			PathParam: "token_id",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "The token's name, unique among the service account's tokens.",
			BodyPath: "name",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "Up to 10 labels for grouping and filtering tokens, each up to 150 characters.",
			BodyPath: "tags",
		},
	},
	Action:          handleIamServiceAccountsTokensUpdate,
	HideHelpCommand: true,
}

var iamServiceAccountsTokensList = cli.Command{
	Name:        "list",
	Usage:       "Lists a service account's tokens, newest first, without their values. Deleted\ntokens are not listed.",
	Description: "Lists a service account's tokens, newest first, without their values. Deleted\ntokens are not listed.\n\nIts action is `service_account_tokens.read`. The organization owner can always\ncall this endpoint. Once the organization has enabled IAM, so can a user whose\nroles allow the action. Service account tokens get `403`.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "filter-name-contains",
			Usage:     "Keeps the tokens whose name contains this text, without regard to case.",
			QueryPath: "filter[name][contains]",
		},
		&requestflag.Flag[[]string]{
			Name:      "filter-status",
			Usage:     "Keeps the tokens with these statuses. One value, or several separated by commas.",
			QueryPath: "filter[status]",
		},
		&requestflag.Flag[[]string]{
			Name:      "filter-tags-overlap",
			Usage:     "Keeps the tokens with at least one of these tags. Repeat the parameter for each tag.",
			QueryPath: "filter[tags][overlaps]",
		},
		&requestflag.Flag[bool]{
			Name:      "filter-used",
			Usage:     "`true` keeps the tokens that have authenticated a request, and `false` the tokens never used.",
			QueryPath: "filter[used]",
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
	Action:          handleIamServiceAccountsTokensList,
	HideHelpCommand: true,
}

var iamServiceAccountsTokensDelete = cli.Command{
	Name:        "delete",
	Usage:       "Deletes a token. A deleted token no longer authenticates and cannot be activated\nagain.",
	Description: "Deletes a token. A deleted token no longer authenticates and cannot be activated\nagain.\n\nIts action is `service_account_tokens.delete`. The organization owner can always\ncall this endpoint. Once the organization has enabled IAM, so can a user whose\nroles allow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "token-id",
			Required:  true,
			PathParam: "token_id",
		},
	},
	Action:          handleIamServiceAccountsTokensDelete,
	HideHelpCommand: true,
}

func handleIamServiceAccountsTokensCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamServiceAccountTokenNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.ServiceAccounts.Tokens.New(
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
		Title:          "iam:service-accounts:tokens create",
		Transform:      transform,
	})
}

func handleIamServiceAccountsTokensRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("token-id") && len(unusedArgs) > 0 {
		cmd.Set("token-id", unusedArgs[0])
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

	params := telnyx.IamServiceAccountTokenGetParams{
		ID: cmd.Value("id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.ServiceAccounts.Tokens.Get(
		ctx,
		cmd.Value("token-id").(string),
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
		Title:          "iam:service-accounts:tokens retrieve",
		Transform:      transform,
	})
}

func handleIamServiceAccountsTokensUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("token-id") && len(unusedArgs) > 0 {
		cmd.Set("token-id", unusedArgs[0])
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

	params := telnyx.IamServiceAccountTokenUpdateParams{
		ID: cmd.Value("id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.ServiceAccounts.Tokens.Update(
		ctx,
		cmd.Value("token-id").(string),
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
		Title:          "iam:service-accounts:tokens update",
		Transform:      transform,
	})
}

func handleIamServiceAccountsTokensList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamServiceAccountTokenListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Iam.ServiceAccounts.Tokens.List(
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
			Title:          "iam:service-accounts:tokens list",
			Transform:      transform,
		})
	} else {
		iter := client.Iam.ServiceAccounts.Tokens.ListAutoPaging(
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
			Title:          "iam:service-accounts:tokens list",
			Transform:      transform,
		})
	}
}

func handleIamServiceAccountsTokensDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("token-id") && len(unusedArgs) > 0 {
		cmd.Set("token-id", unusedArgs[0])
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

	params := telnyx.IamServiceAccountTokenDeleteParams{
		ID: cmd.Value("id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.ServiceAccounts.Tokens.Delete(
		ctx,
		cmd.Value("token-id").(string),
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
		Title:          "iam:service-accounts:tokens delete",
		Transform:      transform,
	})
}
