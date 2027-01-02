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

var sipRegistrationStatusList = cli.Command{
	Name:        "list",
	Usage:       "Returns the live SIP registration status for a Telnyx endpoint: whether it is\ncurrently registered, when the current registration expires, and the last\nresponse Telnyx received from the registrar.",
	Description: "Returns the live SIP registration status for a Telnyx endpoint: whether it is\ncurrently registered, when the current registration expires, and the last\nresponse Telnyx received from the registrar.\n\nThe endpoint supports three credential types, selected with the\n`credential_type` query parameter. Each type is keyed by a different identifier:\n\n| `credential_type`           | Keyed by        | Use case                                                                   |\n| --------------------------- | --------------- | -------------------------------------------------------------------------- |\n| `uac_external_credential`   | `connection_id` | A UAC (SIP attach) connection that registers to an external PBX.           |\n| `telephony_credential`      | `username`      | An ephemeral, one-time-use telephony credential.                           |\n| `sip_credential_connection` | `username`      | A traditional SIP credential connection that registers directly to Telnyx. |\n\nThe authenticated account is taken from your API key; you can only read the\nregistration status of connections and credentials your account owns.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "credential-type",
			Usage:     "The kind of credential to look up. `uac_external_credential` is keyed by `connection_id`; `telephony_credential` and `sip_credential_connection` are keyed by `username`.",
			Required:  true,
			QueryPath: "credential_type",
		},
		&requestflag.Flag[string]{
			Name:      "connection-id",
			Usage:     "Identifier of the UAC connection to look up. Required when `credential_type` is `uac_external_credential`.",
			QueryPath: "connection_id",
		},
		&requestflag.Flag[string]{
			Name:      "username",
			Usage:     "SIP username to look up. Required when `credential_type` is `telephony_credential` or `sip_credential_connection`.",
			QueryPath: "username",
		},
	},
	Action:          handleSipRegistrationStatusList,
	HideHelpCommand: true,
}

func handleSipRegistrationStatusList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SipRegistrationStatusListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SipRegistrationStatus.List(ctx, params, options...)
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
		Title:          "sip-registration-status list",
		Transform:      transform,
	})
}
