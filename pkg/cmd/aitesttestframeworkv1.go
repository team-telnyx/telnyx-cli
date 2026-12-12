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

var aiTestsTestFrameworkV1RetrievePersonalities = cli.Command{
	Name:            "retrieve-personalities",
	Usage:           "Returns the catalogue of test personalities available to your organization. A\npersonality describes how a simulated caller speaks: prompt, language, accent,\nvoice, interruption level, and call-behaviour settings.",
	Description:     "Returns the catalogue of test personalities available to your organization. A\npersonality describes how a simulated caller speaks: prompt, language, accent,\nvoice, interruption level, and call-behaviour settings.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleAITestsTestFrameworkV1RetrievePersonalities,
	HideHelpCommand: true,
}

func handleAITestsTestFrameworkV1RetrievePersonalities(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.AI.Tests.TestFramework.V1.GetPersonalities(ctx, options...)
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
		Title:          "ai:tests:test-framework:v1 retrieve-personalities",
		Transform:      transform,
	})
}
