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

var iamSettingsList = cli.Command{
	Name:            "list",
	Usage:           "Returns whether the organization has enabled IAM. An organization starts with\nIAM disabled, and `updated_at` is `null` until its settings are first changed.",
	Description:     "Returns whether the organization has enabled IAM. An organization starts with\nIAM disabled, and `updated_at` is `null` until its settings are first changed.\n\nOnly the organization owner can call this endpoint. Its action is\n`iam_settings.read`. Other users and service account tokens get `403`.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleIamSettingsList,
	HideHelpCommand: true,
}

var iamSettingsPatchAll = cli.Command{
	Name:        "patch-all",
	Usage:       "Enables or disables IAM for the organization.",
	Description: "Enables or disables IAM for the organization.\n\nOnce IAM is enabled, the roles granted to each user and service account decide\nwhat it may do, and a user or a service account without a grant is refused every\naction. A user signed in with a session or an OAuth token always keeps seven\nactions that no role can remove: `account_levels.read`,\n`in_app_notification.read`, `organization.read`, `self.read`, `self.update`,\n`whoami.read`, and `workspace.read`. The organization owner holds no roles and\nis never refused for a missing grant. Once IAM is on, a scope on one of the\nowner's own API keys still narrows that key.\n\nWhile IAM is disabled, grants and API key scopes change nothing, and users and\nservice accounts keep their existing permissions. Roles, grants, and scopes stay\nas they are, so IAM can be enabled again without rewriting them. A change\napplies to new requests within five seconds.\n\nOnly the organization owner can call this endpoint. Its action is\n`iam_settings.update`. Other users and service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[bool]{
			Name:     "enabled",
			Usage:    "`true` enables IAM for the organization, and `false` disables it.",
			BodyPath: "enabled",
		},
	},
	Action:          handleIamSettingsPatchAll,
	HideHelpCommand: true,
}

func handleIamSettingsList(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Iam.Settings.List(ctx, options...)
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
		Title:          "iam:settings list",
		Transform:      transform,
	})
}

func handleIamSettingsPatchAll(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamSettingPatchAllParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.Settings.PatchAll(ctx, params, options...)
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
		Title:          "iam:settings patch-all",
		Transform:      transform,
	})
}
