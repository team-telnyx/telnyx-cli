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

var enterprisesReputationRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Phone Number Reputation tracks how your outbound caller-IDs are perceived (spam\nrisk, engagement, etc.) across the call-screening ecosystem. This endpoint reads\nthe enterprise-level settings: whether the product is enabled, the refresh\ncadence, and the stored Letter of Authorization document id.",
	Description: "Phone Number Reputation tracks how your outbound caller-IDs are perceived (spam\nrisk, engagement, etc.) across the call-screening ecosystem. This endpoint reads\nthe enterprise-level settings: whether the product is enabled, the refresh\ncadence, and the stored Letter of Authorization document id.\n\nReturns `404` if reputation has never been enabled for this enterprise.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "enterprise-id",
			Required:  true,
			PathParam: "enterprise_id",
		},
	},
	Action:          handleEnterprisesReputationRetrieve,
	HideHelpCommand: true,
}

var enterprisesReputationDisable = cli.Command{
	Name:        "disable",
	Usage:       "Disable Phone Number Reputation. All registered numbers are de-registered as a\ncascade. The enterprise itself is unaffected. Returns `204` on success, `404` if\nreputation is not enabled for this enterprise.",
	Description: "Disable Phone Number Reputation. All registered numbers are de-registered as a\ncascade. The enterprise itself is unaffected. Returns `204` on success, `404` if\nreputation is not enabled for this enterprise.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "enterprise-id",
			Required:  true,
			PathParam: "enterprise_id",
		},
	},
	Action:          handleEnterprisesReputationDisable,
	HideHelpCommand: true,
}

var enterprisesReputationEnable = cli.Command{
	Name:        "enable",
	Usage:       "Activate Phone Number Reputation for the given enterprise. Requires an uploaded\nLetter of Authorization document (the `loa_document_id` references the Telnyx\nDocuments API) and a refresh-frequency selection. After activation, individual\nphone numbers can be registered via `POST .../reputation/numbers`.",
	Description: "Activate Phone Number Reputation for the given enterprise. Requires an uploaded\nLetter of Authorization document (the `loa_document_id` references the Telnyx\nDocuments API) and a refresh-frequency selection. After activation, individual\nphone numbers can be registered via `POST .../reputation/numbers`.\n\n**Prerequisite**: the calling user must have agreed to the Phone Number\nReputation Terms of Service (`POST /terms_of_service/number_reputation/agree`).\n\nFailure modes:\n\n- `403` - Phone Number Reputation Terms of Service not accepted.\n- `404` - enterprise does not exist or does not belong to your account.\n- `400` - reputation already enabled for this enterprise.\n- `422` - `loa_document_id` missing or `check_frequency` invalid.\n\n**Pricing:** This is a billable action. See https://telnyx.com/pricing/numbers\nfor current pricing.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "enterprise-id",
			Required:  true,
			PathParam: "enterprise_id",
		},
		&requestflag.Flag[string]{
			Name:     "loa-document-id",
			Usage:    "Id of the signed Letter of Authorization document, returned by the Telnyx Documents API after upload (upload via `POST /v2/documents`; see https://developers.telnyx.com/api/documents).",
			Required: true,
			BodyPath: "loa_document_id",
		},
		&requestflag.Flag[string]{
			Name:     "check-frequency",
			Usage:    "How often Telnyx refreshes the stored reputation data for this enterprise's registered numbers.",
			BodyPath: "check_frequency",
		},
	},
	Action:          handleEnterprisesReputationEnable,
	HideHelpCommand: true,
}

var enterprisesReputationUpdateFrequency = cli.Command{
	Name:        "update-frequency",
	Usage:       "Update how often Telnyx refreshes the reputation data for this enterprise's\nregistered numbers. The new frequency takes effect on the next scheduled\nrefresh.",
	Description: "Update how often Telnyx refreshes the reputation data for this enterprise's\nregistered numbers. The new frequency takes effect on the next scheduled\nrefresh.\n\nThe enterprise's reputation must be in `approved` status. A request made while\nthe status is `pending` is rejected with `400 Bad Request`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "enterprise-id",
			Required:  true,
			PathParam: "enterprise_id",
		},
		&requestflag.Flag[string]{
			Name:     "check-frequency",
			Usage:    "How often Telnyx refreshes the stored reputation data for this enterprise's registered numbers.",
			Required: true,
			BodyPath: "check_frequency",
		},
	},
	Action:          handleEnterprisesReputationUpdateFrequency,
	HideHelpCommand: true,
}

var enterprisesReputationUpdateWebhook = cli.Command{
	Name:        "update-webhook",
	Usage:       "Set the HTTPS URL that receives number-ownership events for this enterprise:\n`number_reputation.number.flagged`, `number_reputation.number.removed` and\n`number_reputation.external_verification.status_changed`. Send\n`webhook_url: null` to stop receiving them.",
	Description: "Set the HTTPS URL that receives number-ownership events for this enterprise:\n`number_reputation.number.flagged`, `number_reputation.number.removed` and\n`number_reputation.external_verification.status_changed`. Send\n`webhook_url: null` to stop receiving them.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "enterprise-id",
			Required:  true,
			PathParam: "enterprise_id",
		},
		&requestflag.Flag[*string]{
			Name:     "webhook-url",
			Usage:    "HTTPS URL on a publicly routable host. Send `null` to stop receiving number-ownership events.",
			Required: true,
			BodyPath: "webhook_url",
		},
	},
	Action:          handleEnterprisesReputationUpdateWebhook,
	HideHelpCommand: true,
}

func handleEnterprisesReputationRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("enterprise-id") && len(unusedArgs) > 0 {
		cmd.Set("enterprise-id", unusedArgs[0])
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
	_, err = client.Enterprises.Reputation.Get(ctx, cmd.Value("enterprise-id").(string), options...)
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
		Title:          "enterprises:reputation retrieve",
		Transform:      transform,
	})
}

func handleEnterprisesReputationDisable(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("enterprise-id") && len(unusedArgs) > 0 {
		cmd.Set("enterprise-id", unusedArgs[0])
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

	return client.Enterprises.Reputation.Disable(ctx, cmd.Value("enterprise-id").(string), options...)
}

func handleEnterprisesReputationEnable(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("enterprise-id") && len(unusedArgs) > 0 {
		cmd.Set("enterprise-id", unusedArgs[0])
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

	params := telnyx.EnterpriseReputationEnableParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Enterprises.Reputation.Enable(
		ctx,
		cmd.Value("enterprise-id").(string),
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
		Title:          "enterprises:reputation enable",
		Transform:      transform,
	})
}

func handleEnterprisesReputationUpdateFrequency(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("enterprise-id") && len(unusedArgs) > 0 {
		cmd.Set("enterprise-id", unusedArgs[0])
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

	params := telnyx.EnterpriseReputationUpdateFrequencyParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Enterprises.Reputation.UpdateFrequency(
		ctx,
		cmd.Value("enterprise-id").(string),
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
		Title:          "enterprises:reputation update-frequency",
		Transform:      transform,
	})
}

func handleEnterprisesReputationUpdateWebhook(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("enterprise-id") && len(unusedArgs) > 0 {
		cmd.Set("enterprise-id", unusedArgs[0])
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

	params := telnyx.EnterpriseReputationUpdateWebhookParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Enterprises.Reputation.UpdateWebhook(
		ctx,
		cmd.Value("enterprise-id").(string),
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
		Title:          "enterprises:reputation update-webhook",
		Transform:      transform,
	})
}
