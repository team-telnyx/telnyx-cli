// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/team-telnyx/telnyx-cli/internal/apiquery"
	"github.com/team-telnyx/telnyx-go/v4"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var termsOfServiceBrandedCallingAgree = cli.Command{
	Name:            "agree",
	Usage:           "Records the authenticated user's agreement to the current Branded Calling ToS.\nNo body required. Idempotent - re-calling after agreement is a no-op and returns\nthe existing agreement.",
	Description:     "Records the authenticated user's agreement to the current Branded Calling ToS.\nNo body required. Idempotent - re-calling after agreement is a no-op and returns\nthe existing agreement.\n\nThis is a prerequisite for activating Branded Calling on any enterprise\n(`POST /enterprises/{id}/branded_calling`); without an agreement, activation\nreturns `403`.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleTermsOfServiceBrandedCallingAgree,
	HideHelpCommand: true,
}

func handleTermsOfServiceBrandedCallingAgree(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.TermsOfService.BrandedCalling.Agree(ctx, options...)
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
		Title:          "terms-of-service:branded-calling agree",
		Transform:      transform,
	})
}
