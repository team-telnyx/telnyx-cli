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
	Usage:           "Returns IAM enablement and the organization's API-key and service account token\nrules. An organization starts with IAM disabled, and `updated_at` is `null`\nuntil its settings are first changed.",
	Description:     "Returns IAM enablement and the organization's API-key and service account token\nrules. An organization starts with IAM disabled, and `updated_at` is `null`\nuntil its settings are first changed.\n\nRules apply when IAM is enabled and enforcement is active. API-key lifetime caps\napply on creation and user updates; service account token lifetime caps apply on\ncreation only. Existing credentials are not rewritten.\n\nIts action is `iam_settings.read`. The organization owner can always call this\nendpoint. Once the organization has enabled IAM, so can a user whose roles allow\nthe action. Service account tokens get `403`.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleIamSettingsList,
	HideHelpCommand: true,
}

var iamSettingsPatchAll = requestflag.WithInnerFlags(cli.Command{
	Name:        "patch-all",
	Usage:       "Updates IAM enablement and the organization's API-key and service account token\nrules.",
	Description: "Updates IAM enablement and the organization's API-key and service account token\nrules.\n\nOnce IAM is enabled, the roles granted to each user, group, and service account\ndecide what it may do, and a user or a service account without a grant is\nrefused every action. A user signed in with a session or an OAuth token always\nkeeps seven actions that no role can remove: `account_levels.read`,\n`in_app_notification.read`, `organization.read`, `self.read`, `self.update`,\n`whoami.read`, and `workspace.read`. The organization owner holds no roles and\nis never refused for a missing grant. Once IAM is on, a scope on one of the\nowner's own API keys still narrows that key.\n\nWhile IAM is disabled, grants, API key scopes, and credential rules change\nnothing, and users and service accounts keep their existing permissions. Roles,\ngrants, scopes, and rules stay as they are, so IAM can be enabled again without\nrewriting them. Omitted fields keep their current values; setting a lifetime cap\nto `null` clears it. Existing credentials are not rewritten. A change applies to\nnew requests within five seconds.\n\nIts action is `iam_settings.update`. The organization owner can always call this\nendpoint. Once the organization has enabled IAM, so can a user whose roles allow\nthe action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[bool]{
			Name:     "enabled",
			Usage:    "`true` enables IAM for the organization, and `false` disables it.",
			BodyPath: "enabled",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "service-account-token-rules",
			BodyPath: "service_account_token_rules",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "v2-api-key-rules",
			BodyPath: "v2_api_key_rules",
		},
	},
	Action:          handleIamSettingsPatchAll,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"service-account-token-rules": {
		&requestflag.InnerFlag[*int64]{
			Name:       "service-account-token-rules.max-lifetime-days",
			Usage:      "Maximum lifetime in days from creation. Null clears the cap; omission preserves it. Requires an explicit expires_at when enforced.",
			InnerField: "max_lifetime_days",
		},
	},
	"v2-api-key-rules": {
		&requestflag.InnerFlag[*int64]{
			Name:       "v2-api-key-rules.max-lifetime-days",
			Usage:      "Maximum lifetime in days from creation. Null clears the cap; omission preserves it. Requires an explicit expires_at when enforced.",
			InnerField: "max_lifetime_days",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "v2-api-key-rules.require-scope",
			Usage:      "Require an explicit scope when using an API key, including on IAM-exempt requests.",
			InnerField: "require_scope",
		},
	},
})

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
