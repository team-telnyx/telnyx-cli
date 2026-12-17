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

var iamServiceAccountsFederatedCredentialsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Adds a federated credential to an active service account. A federated credential\nnames GitHub Actions workflow runs of a repository. A token GitHub signs for one\nof those runs then authenticates as the service account, when its audience is\n`https://api.telnyx.com/v2/iam/service_accounts/{id}`, so the workload stores no\nTelnyx credential.",
	Description: "Adds a federated credential to an active service account. A federated credential\nnames GitHub Actions workflow runs of a repository. A token GitHub signs for one\nof those runs then authenticates as the service account, when its audience is\n`https://api.telnyx.com/v2/iam/service_accounts/{id}`, so the workload stores no\nTelnyx credential.\n\nThis endpoint takes an API key or a Mission Control Portal session, not an OAuth\naccess token.\n\nIts action is `service_accounts.update`. The organization owner can always call\nthis endpoint. Once the organization has enabled IAM, so can a user whose roles\nallow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "params",
			Usage:    "The GitHub Actions workflow runs a federated credential of type `github` names.",
			Required: true,
			BodyPath: "params",
		},
		&requestflag.Flag[string]{
			Name:     "type",
			Usage:    "The platform that signs the workloads' tokens.",
			Required: true,
			BodyPath: "type",
		},
	},
	Action:          handleIamServiceAccountsFederatedCredentialsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"params": {
		&requestflag.InnerFlag[string]{
			Name:       "params.owner",
			Usage:      "The name of the GitHub user or organization that owns the repository, compared without regard to case.",
			InnerField: "owner",
		},
		&requestflag.InnerFlag[string]{
			Name:       "params.repository",
			Usage:      "The repository's name, without the owner, compared without regard to case.",
			InnerField: "repository",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "params.ref",
			Usage:      "The Git ref the workflow must run on, such as `refs/heads/main`. Leave it out for any ref.",
			InnerField: "ref",
		},
	},
})

var iamServiceAccountsFederatedCredentialsList = cli.Command{
	Name:        "list",
	Usage:       "Lists a service account's federated credentials.",
	Description: "Lists a service account's federated credentials.\n\nIts action is `service_accounts.read`. The organization owner can always call\nthis endpoint. Once the organization has enabled IAM, so can a user whose roles\nallow the action. Service account tokens get `403`.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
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
	Action:          handleIamServiceAccountsFederatedCredentialsList,
	HideHelpCommand: true,
}

var iamServiceAccountsFederatedCredentialsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Deletes a federated credential. Tokens of the workloads it named no longer\nauthenticate as the service account, unless another of its federated credentials\nnames them.",
	Description: "Deletes a federated credential. Tokens of the workloads it named no longer\nauthenticate as the service account, unless another of its federated credentials\nnames them.\n\nIts action is `service_accounts.update`. The organization owner can always call\nthis endpoint. Once the organization has enabled IAM, so can a user whose roles\nallow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "credential-id",
			Required:  true,
			PathParam: "credential_id",
		},
	},
	Action:          handleIamServiceAccountsFederatedCredentialsDelete,
	HideHelpCommand: true,
}

func handleIamServiceAccountsFederatedCredentialsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamServiceAccountFederatedCredentialNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.ServiceAccounts.FederatedCredentials.New(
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
		Title:          "iam:service-accounts:federated-credentials create",
		Transform:      transform,
	})
}

func handleIamServiceAccountsFederatedCredentialsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamServiceAccountFederatedCredentialListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Iam.ServiceAccounts.FederatedCredentials.List(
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
			Title:          "iam:service-accounts:federated-credentials list",
			Transform:      transform,
		})
	} else {
		iter := client.Iam.ServiceAccounts.FederatedCredentials.ListAutoPaging(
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
			Title:          "iam:service-accounts:federated-credentials list",
			Transform:      transform,
		})
	}
}

func handleIamServiceAccountsFederatedCredentialsDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("credential-id") && len(unusedArgs) > 0 {
		cmd.Set("credential-id", unusedArgs[0])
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

	params := telnyx.IamServiceAccountFederatedCredentialDeleteParams{
		ID: cmd.Value("id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.ServiceAccounts.FederatedCredentials.Delete(
		ctx,
		cmd.Value("credential-id").(string),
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
		Title:          "iam:service-accounts:federated-credentials delete",
		Transform:      transform,
	})
}
