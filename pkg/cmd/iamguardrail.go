// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/team-telnyx/telnyx-cli/internal/apiquery"
	"github.com/team-telnyx/telnyx-go/v4"
	"github.com/urfave/cli/v3"
)

var iamGuardrailDeleteAll = cli.Command{
	Name:            "delete-all",
	Usage:           "Deletes every statement of the organization's guardrail, so the organization has\nno guardrail.",
	Description:     "Deletes every statement of the organization's guardrail, so the organization has\nno guardrail.\n\nIts action is `iam_guardrail.update`.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleIamGuardrailDeleteAll,
	HideHelpCommand: true,
}

func handleIamGuardrailDeleteAll(ctx context.Context, cmd *cli.Command) error {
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

	return client.Iam.Guardrail.DeleteAll(ctx, options...)
}
