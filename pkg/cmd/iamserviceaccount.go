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

var iamServiceAccountsCreate = cli.Command{
	Name:        "create",
	Usage:       "Creates a service account, a principal for a workload such as a server, a\npipeline, or an integration. It starts `active` and authenticates with tokens of\nits own, created at `POST /v2/iam/service_accounts/{id}/tokens`. Give it roles\nwith `POST /v2/iam/grants`.",
	Description: "Creates a service account, a principal for a workload such as a server, a\npipeline, or an integration. It starts `active` and authenticates with tokens of\nits own, created at `POST /v2/iam/service_accounts/{id}/tokens`. Give it roles\nwith `POST /v2/iam/grants`.\n\nIts action is `service_accounts.create`. The organization owner can always call\nthis endpoint. Once the organization has enabled IAM, so can a user whose roles\nallow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "The service account's name, unique among the organization's service accounts.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[*string]{
			Name:     "description",
			Usage:    "What the service account is for.",
			BodyPath: "description",
		},
	},
	Action:          handleIamServiceAccountsCreate,
	HideHelpCommand: true,
}

var iamServiceAccountsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns one of the organization's service accounts.",
	Description: "Returns one of the organization's service accounts.\n\nIts action is `service_accounts.read`. The organization owner can always call\nthis endpoint. Once the organization has enabled IAM, so can a user whose roles\nallow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleIamServiceAccountsRetrieve,
	HideHelpCommand: true,
}

var iamServiceAccountsUpdate = cli.Command{
	Name:        "update",
	Usage:       "Changes a service account's name, its description, or both. A field left out\nkeeps its value.",
	Description: "Changes a service account's name, its description, or both. A field left out\nkeeps its value.\n\nIts action is `service_accounts.update`. The organization owner can always call\nthis endpoint. Once the organization has enabled IAM, so can a user whose roles\nallow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[*string]{
			Name:     "description",
			Usage:    "What the service account is for.",
			BodyPath: "description",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "The service account's name, unique among the organization's service accounts.",
			BodyPath: "name",
		},
	},
	Action:          handleIamServiceAccountsUpdate,
	HideHelpCommand: true,
}

var iamServiceAccountsList = cli.Command{
	Name:        "list",
	Usage:       "Lists the organization's service accounts, newest first. Deleted service\naccounts are not listed.",
	Description: "Lists the organization's service accounts, newest first. Deleted service\naccounts are not listed.\n\nIts action is `service_accounts.read`. The organization owner can always call\nthis endpoint. Once the organization has enabled IAM, so can a user whose roles\nallow the action. Service account tokens get `403`.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "filter-name-contains",
			Usage:     "Keeps the service accounts whose name contains this text, without regard to case.",
			QueryPath: "filter[name][contains]",
		},
		&requestflag.Flag[[]string]{
			Name:      "filter-status",
			Usage:     "Keeps the service accounts with these statuses. One value, or several separated by commas.",
			QueryPath: "filter[status]",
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
	Action:          handleIamServiceAccountsList,
	HideHelpCommand: true,
}

var iamServiceAccountsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Deletes a service account and every token it holds. A deleted service account is\nno longer listed, and its tokens no longer authenticate.",
	Description: "Deletes a service account and every token it holds. A deleted service account is\nno longer listed, and its tokens no longer authenticate.\n\nIts action is `service_accounts.delete`. The organization owner can always call\nthis endpoint. Once the organization has enabled IAM, so can a user whose roles\nallow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleIamServiceAccountsDelete,
	HideHelpCommand: true,
}

func handleIamServiceAccountsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamServiceAccountNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.ServiceAccounts.New(ctx, params, options...)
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
		Title:          "iam:service-accounts create",
		Transform:      transform,
	})
}

func handleIamServiceAccountsRetrieve(ctx context.Context, cmd *cli.Command) error {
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

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.ServiceAccounts.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "iam:service-accounts retrieve",
		Transform:      transform,
	})
}

func handleIamServiceAccountsUpdate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamServiceAccountUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.ServiceAccounts.Update(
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
		Title:          "iam:service-accounts update",
		Transform:      transform,
	})
}

func handleIamServiceAccountsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamServiceAccountListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Iam.ServiceAccounts.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "iam:service-accounts list",
			Transform:      transform,
		})
	} else {
		iter := client.Iam.ServiceAccounts.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "iam:service-accounts list",
			Transform:      transform,
		})
	}
}

func handleIamServiceAccountsDelete(ctx context.Context, cmd *cli.Command) error {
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

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.ServiceAccounts.Delete(ctx, cmd.Value("id").(string), options...)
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
		Title:          "iam:service-accounts delete",
		Transform:      transform,
	})
}
