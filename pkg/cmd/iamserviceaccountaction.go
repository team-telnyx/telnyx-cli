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

var iamServiceAccountsActionsDisable = cli.Command{
	Name:        "disable",
	Usage:       "Sets a service account to `inactive` and deactivates every active token it\nholds, so none of them authenticates until the service account is enabled and\neach token is activated again.",
	Description: "Sets a service account to `inactive` and deactivates every active token it\nholds, so none of them authenticates until the service account is enabled and\neach token is activated again.\n\nIts action is `service_accounts.disable`. The organization owner can always call\nthis endpoint. Once the organization has enabled IAM, so can a user whose roles\nallow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleIamServiceAccountsActionsDisable,
	HideHelpCommand: true,
}

var iamServiceAccountsActionsEnable = cli.Command{
	Name:        "enable",
	Usage:       "Sets a service account back to `active`. Its tokens keep their status, so a\ntoken that was deactivated, including by\n`POST /v2/iam/service_accounts/{id}/actions/disable`, stays `inactive` until it\nis activated.",
	Description: "Sets a service account back to `active`. Its tokens keep their status, so a\ntoken that was deactivated, including by\n`POST /v2/iam/service_accounts/{id}/actions/disable`, stays `inactive` until it\nis activated.\n\nIts action is `service_accounts.enable`. The organization owner can always call\nthis endpoint. Once the organization has enabled IAM, so can a user whose roles\nallow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleIamServiceAccountsActionsEnable,
	HideHelpCommand: true,
}

func handleIamServiceAccountsActionsDisable(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Iam.ServiceAccounts.Actions.Disable(ctx, cmd.Value("id").(string), options...)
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
		Title:          "iam:service-accounts:actions disable",
		Transform:      transform,
	})
}

func handleIamServiceAccountsActionsEnable(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Iam.ServiceAccounts.Actions.Enable(ctx, cmd.Value("id").(string), options...)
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
		Title:          "iam:service-accounts:actions enable",
		Transform:      transform,
	})
}
