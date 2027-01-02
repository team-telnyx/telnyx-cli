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

var machinePaymentsAccountCredit = cli.Command{
	Name:        "account-credit",
	Usage:       "Creates an account credit using the Machine Payment Protocol (MPP), an HTTP-402\npayment flow for machines and agents.",
	Description: "Creates an account credit using the Machine Payment Protocol (MPP), an HTTP-402\npayment flow for machines and agents.\n\nThe flow has two steps. First, send an authenticated request with the\n`amount_usd` to credit; the response is `402 Payment Required` with one or more\npayment challenges (for example separate Tempo and Stripe challenges) in the\n`WWW-Authenticate` header. Second, retry the request with an\n`Authorization: Payment ...` credential constructed from the challenge; on\nsuccess the response includes the credited transaction and a `Payment-Receipt`\nheader.\n\nThe credited account is never chosen by the request body: the initial request\ncredits the account of the authenticated user, and a paid retry credits the\naccount bound to the verified payment credential. The amount must be within the\nconfigured bounds (by default between 5.00 and 500.00 USD).\n\nSuccessful paid retries are idempotent — when Rails reaches its\nduplicate-transaction lookup for an already-recorded payment, it returns the\nexisting transaction with `created: false` instead of crediting the account\nagain. This deduplication applies to successful fulfillment: re-sending the same\nStripe credential may instead be rejected by the upstream provider as an\nidempotent replay and return `402 Payment Required` rather than the existing\ntransaction.\n\n> **Warning: the payment credential is bound to a specific Telnyx account ID.**\n> A payment is captured before the bound account is validated. If the credential\n> names an account that is missing, suspended, blocked, cancelled, dormant, or\n> ineligible for the tier, the payment is captured but **no account is\n> credited**. If the credential names a different but eligible account, that\n> account is credited — the service does not compare it against the payer's\n> account. There is **no automatic refund**: if the captured payment does not\n> credit the intended account, contact Telnyx support for remediation.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "amount-usd",
			Usage:    "Amount to credit in USD, as a decimal string with up to two fractional digits (by default between 5.00 and 500.00). The request body is required on the initial challenge request and remains required on a paid retry, where you re-send the identical body plus the payment credential — the credential, not the body, selects the payment, and the retried body is not re-validated.",
			Required: true,
			BodyPath: "amount_usd",
		},
	},
	Action:          handleMachinePaymentsAccountCredit,
	HideHelpCommand: true,
}

func handleMachinePaymentsAccountCredit(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.MachinePaymentAccountCreditParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MachinePayments.AccountCredit(ctx, params, options...)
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
		Title:          "machine-payments account-credit",
		Transform:      transform,
	})
}
