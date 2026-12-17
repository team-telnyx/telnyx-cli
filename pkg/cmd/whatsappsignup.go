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

var whatsappSignupList = cli.Command{
	Name:        "list",
	Usage:       "List finished WhatsApp Embedded Signup sessions, with status `SUCCESS` or\n`FAILURE`, newest first. Use the `errors` of a failed session to see why\nprovisioning stopped.",
	Description: "List finished WhatsApp Embedded Signup sessions, with status `SUCCESS` or\n`FAILURE`, newest first. Use the `errors` of a failed session to see why\nprovisioning stopped.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[any]{
			Name:      "filter-created-at-gte",
			Usage:     "Return sessions created at or after this time (RFC 3339)",
			QueryPath: "filter[created_at][gte]",
		},
		&requestflag.Flag[any]{
			Name:      "filter-created-at-lte",
			Usage:     "Return sessions created at or before this time (RFC 3339)",
			QueryPath: "filter[created_at][lte]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-customer-id",
			Usage:     "Filter by the tech provider customer reference",
			QueryPath: "filter[customer_id]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-hosted-signup-id",
			Usage:     "Filter by the hosted signup ID that produced the session",
			QueryPath: "filter[hosted_signup_id]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-waba-id",
			Usage:     "Filter by Meta WABA ID",
			QueryPath: "filter[waba_id]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleWhatsappSignupList,
	HideHelpCommand: true,
}

var whatsappSignupRetrieveStatus = cli.Command{
	Name:        "retrieve-status",
	Usage:       "Retrieve the current state and status of a WhatsApp Embedded Signup session.",
	Description: "Retrieve the current state and status of a WhatsApp Embedded Signup session.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleWhatsappSignupRetrieveStatus,
	HideHelpCommand: true,
}

func handleWhatsappSignupList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.WhatsappSignupListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Whatsapp.Signup.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "whatsapp:signup list",
			Transform:      transform,
		})
	} else {
		iter := client.Whatsapp.Signup.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "whatsapp:signup list",
			Transform:      transform,
		})
	}
}

func handleWhatsappSignupRetrieveStatus(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Whatsapp.Signup.GetStatus(ctx, cmd.Value("id").(string), options...)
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
		Title:          "whatsapp:signup retrieve-status",
		Transform:      transform,
	})
}
