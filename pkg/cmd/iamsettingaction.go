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

var iamSettingsActionsApplyTemplate = cli.Command{
	Name:        "apply-template",
	Usage:       "Organization owner only. Seeds an empty guardrail, denies v2_api_key\nauthentication on regular IAM requests, denies API-key creation, and sets the\nSAT lifetime cap to exactly 90 days. Preserves IAM enablement and API-key rules.\nExisting tokens and IAM-exempt routes are unchanged. Steps persist\nindependently; on failure earlier successes remain and later steps are skipped.\nRepeating the request reuses existing statements.",
	Description: "Organization owner only. Seeds an empty guardrail, denies v2_api_key\nauthentication on regular IAM requests, denies API-key creation, and sets the\nSAT lifetime cap to exactly 90 days. Preserves IAM enablement and API-key rules.\nExisting tokens and IAM-exempt routes are unchanged. Steps persist\nindependently; on failure earlier successes remain and later steps are skipped.\nRepeating the request reuses existing statements.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "template",
			Usage:    `Allowed values: "enterprise".`,
			Required: true,
			BodyPath: "template",
		},
	},
	Action:          handleIamSettingsActionsApplyTemplate,
	HideHelpCommand: true,
}

func handleIamSettingsActionsApplyTemplate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamSettingActionApplyTemplateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.Settings.Actions.ApplyTemplate(ctx, params, options...)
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
		Title:          "iam:settings:actions apply-template",
		Transform:      transform,
	})
}
