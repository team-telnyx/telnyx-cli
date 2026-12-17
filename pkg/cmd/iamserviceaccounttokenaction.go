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

var iamServiceAccountsTokensActionsActivate = cli.Command{
	Name:        "activate",
	Usage:       "Sets a token to `active`. The service account must be active. A token\nauthenticates while it is `active`, its service account is `active`, and it has\nnot expired.",
	Description: "Sets a token to `active`. The service account must be active. A token\nauthenticates while it is `active`, its service account is `active`, and it has\nnot expired.\n\nIts action is `service_account_tokens.activate`. The organization owner can\nalways call this endpoint. Once the organization has enabled IAM, so can a user\nwhose roles allow the action. Service account tokens get `403`.",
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
	Action:          handleIamServiceAccountsTokensActionsActivate,
	HideHelpCommand: true,
}

var iamServiceAccountsTokensActionsDeactivate = cli.Command{
	Name:        "deactivate",
	Usage:       "Sets a token to `inactive`, so it stops authenticating until it is activated\nagain. The service account must be active. To stop every token of a service\naccount at once, disable the service account.",
	Description: "Sets a token to `inactive`, so it stops authenticating until it is activated\nagain. The service account must be active. To stop every token of a service\naccount at once, disable the service account.\n\nIts action is `service_account_tokens.deactivate`. The organization owner can\nalways call this endpoint. Once the organization has enabled IAM, so can a user\nwhose roles allow the action. Service account tokens get `403`.",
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
	Action:          handleIamServiceAccountsTokensActionsDeactivate,
	HideHelpCommand: true,
}

func handleIamServiceAccountsTokensActionsActivate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamServiceAccountTokenActionActivateParams{
		ID: cmd.Value("id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.ServiceAccounts.Tokens.Actions.Activate(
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
		Title:          "iam:service-accounts:tokens:actions activate",
		Transform:      transform,
	})
}

func handleIamServiceAccountsTokensActionsDeactivate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamServiceAccountTokenActionDeactivateParams{
		ID: cmd.Value("id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.ServiceAccounts.Tokens.Actions.Deactivate(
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
		Title:          "iam:service-accounts:tokens:actions deactivate",
		Transform:      transform,
	})
}
