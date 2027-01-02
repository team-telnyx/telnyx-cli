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

var aiToolsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Create a new custom AI tool that can be attached to AI assistants.",
	Description: "Create a new custom AI tool that can be attached to AI assistants.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "display-name",
			Required: true,
			BodyPath: "display_name",
		},
		&requestflag.Flag[string]{
			Name:     "type",
			Required: true,
			BodyPath: "type",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "client-side-tool",
			BodyPath: "client_side_tool",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "function",
			BodyPath: "function",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "handoff",
			BodyPath: "handoff",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "invite",
			BodyPath: "invite",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "pay",
			BodyPath: "pay",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "retrieval",
			BodyPath: "retrieval",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-ms",
			Default:  5000,
			BodyPath: "timeout_ms",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "update-dynamic-variables",
			Usage:    "Configuration for an update_dynamic_variables tool.",
			BodyPath: "update_dynamic_variables",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "vision",
			BodyPath: "vision",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "webhook",
			BodyPath: "webhook",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAIToolsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"pay": {
		&requestflag.InnerFlag[string]{
			Name:       "pay.connector-name",
			Usage:      "The name of the pay connector configured in the Telnyx API. Must reference an existing pay connector for this organization.",
			InnerField: "connector_name",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "pay.connector-parameters",
			Usage:      "Custom key/value parameters forwarded to the pay connector as `parameters` in the processor request. String values may use `{{dynamic_variable}}` templating, resolved per call.",
			InnerField: "connector_parameters",
		},
		&requestflag.InnerFlag[string]{
			Name:       "pay.currency",
			Usage:      "Default currency for payments processed by this tool.",
			InnerField: "currency",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "pay.description",
			Usage:      "Description of the pay tool shown to the assistant so it knows when to call the tool. Not sent to the payment connector — the per-call `description` argument the assistant passes is what reaches the processor.",
			InnerField: "description",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "pay.inter-digit-timeout-millis",
			Usage:      "Time in milliseconds to wait between consecutive DTMF digits. Omitted means the platform default (5000) applies.",
			InnerField: "inter_digit_timeout_millis",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "pay.max-attempts",
			Usage:      "Maximum number of attempts for each payment collection step. Omitted means the platform default (3) applies.",
			InnerField: "max_attempts",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "pay.min-postal-code-length",
			Usage:      "Minimum number of digits the caller must enter when collecting a credit-card billing postal code. Applies only when `postal_code` prompts the caller. Omitted means the platform default (1) applies. The maximum number of digits collected is the greater of 10 and this value. This does not validate the length of a postal code supplied directly in `postal_code`.",
			InnerField: "min_postal_code_length",
		},
		&requestflag.InnerFlag[string]{
			Name:       "pay.payment-method",
			Usage:      "Default payment method for payments processed by this tool.",
			InnerField: "payment_method",
		},
		&requestflag.InnerFlag[any]{
			Name:       "pay.postal-code",
			Usage:      "Controls billing postal code collection for credit-card payments. Set to `false` to skip the postal code prompt without supplying a postal code to the payment connector (non-US cards, e.g. Irish Eircodes). Set to `true` to prompt the caller. Supply a non-empty string, such as `\"90210\"`, to use that postal code without prompting. This option does not affect ACH debit payments or payments using an existing token.",
			InnerField: "postal_code",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "pay.prompts",
			Usage:      "Custom text-to-speech prompts keyed by payment collection step. The AI assistant merges its own card-number prompt into this map, matching on the same step keys.",
			InnerField: "prompts",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "pay.timeout-millis",
			Usage:      "Time in milliseconds to wait for DTMF input for each collection step. Omitted means the platform default (5000) applies. Increase this for slower entry, e.g. a 16-digit card number.",
			InnerField: "timeout_millis",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "pay.valid-card-types",
			Usage:      "Restricts accepted card numbers to the listed card types. When the caller enters a card number that does not match one of the listed types, Pay treats the input as invalid and re-prompts for the card number.",
			InnerField: "valid_card_types",
		},
	},
	"update-dynamic-variables": {
		&requestflag.InnerFlag[string]{
			Name:       "update-dynamic-variables.description",
			Usage:      "Description of the tool passed to the assistant, guiding when to call it and which variables to update.",
			InnerField: "description",
		},
		&requestflag.InnerFlag[string]{
			Name:       "update-dynamic-variables.name",
			Usage:      "The function name surfaced to the LLM. Must match the OpenAI function-name pattern `^[a-zA-Z0-9_-]+$` and be unique across the assistant's function, webhook, and client_side tools.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "update-dynamic-variables.updatable-variables",
			Usage:      "The dynamic variables the assistant is allowed to write. At least one is required.",
			InnerField: "updatable_variables",
		},
	},
	"vision": {
		&requestflag.InnerFlag[int64]{
			Name:       "vision.max-frame-age-secs",
			Usage:      "Frames received longer ago than this many seconds are not shown to the assistant, so it never describes a frozen or disconnected camera as live.",
			InnerField: "max_frame_age_secs",
		},
	},
})

var aiToolsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Retrieve the details of a specific AI tool.",
	Description: "Retrieve the details of a specific AI tool.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "tool-id",
			Required:  true,
			PathParam: "tool_id",
		},
	},
	Action:          handleAIToolsRetrieve,
	HideHelpCommand: true,
}

var aiToolsUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:        "update",
	Usage:       "Update the configuration of an existing AI tool.",
	Description: "Update the configuration of an existing AI tool.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "tool-id",
			Required:  true,
			PathParam: "tool_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "client-side-tool",
			BodyPath: "client_side_tool",
		},
		&requestflag.Flag[string]{
			Name:     "display-name",
			BodyPath: "display_name",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "function",
			BodyPath: "function",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "handoff",
			BodyPath: "handoff",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "invite",
			BodyPath: "invite",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "pay",
			BodyPath: "pay",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "retrieval",
			BodyPath: "retrieval",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-ms",
			BodyPath: "timeout_ms",
		},
		&requestflag.Flag[string]{
			Name:     "type",
			BodyPath: "type",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "update-dynamic-variables",
			Usage:    "Configuration for an update_dynamic_variables tool.",
			BodyPath: "update_dynamic_variables",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "vision",
			BodyPath: "vision",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "webhook",
			BodyPath: "webhook",
		},
	},
	Action:          handleAIToolsUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"pay": {
		&requestflag.InnerFlag[string]{
			Name:       "pay.connector-name",
			Usage:      "The name of the pay connector configured in the Telnyx API. Must reference an existing pay connector for this organization.",
			InnerField: "connector_name",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "pay.connector-parameters",
			Usage:      "Custom key/value parameters forwarded to the pay connector as `parameters` in the processor request. String values may use `{{dynamic_variable}}` templating, resolved per call.",
			InnerField: "connector_parameters",
		},
		&requestflag.InnerFlag[string]{
			Name:       "pay.currency",
			Usage:      "Default currency for payments processed by this tool.",
			InnerField: "currency",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "pay.description",
			Usage:      "Description of the pay tool shown to the assistant so it knows when to call the tool. Not sent to the payment connector — the per-call `description` argument the assistant passes is what reaches the processor.",
			InnerField: "description",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "pay.inter-digit-timeout-millis",
			Usage:      "Time in milliseconds to wait between consecutive DTMF digits. Omitted means the platform default (5000) applies.",
			InnerField: "inter_digit_timeout_millis",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "pay.max-attempts",
			Usage:      "Maximum number of attempts for each payment collection step. Omitted means the platform default (3) applies.",
			InnerField: "max_attempts",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "pay.min-postal-code-length",
			Usage:      "Minimum number of digits the caller must enter when collecting a credit-card billing postal code. Applies only when `postal_code` prompts the caller. Omitted means the platform default (1) applies. The maximum number of digits collected is the greater of 10 and this value. This does not validate the length of a postal code supplied directly in `postal_code`.",
			InnerField: "min_postal_code_length",
		},
		&requestflag.InnerFlag[string]{
			Name:       "pay.payment-method",
			Usage:      "Default payment method for payments processed by this tool.",
			InnerField: "payment_method",
		},
		&requestflag.InnerFlag[any]{
			Name:       "pay.postal-code",
			Usage:      "Controls billing postal code collection for credit-card payments. Set to `false` to skip the postal code prompt without supplying a postal code to the payment connector (non-US cards, e.g. Irish Eircodes). Set to `true` to prompt the caller. Supply a non-empty string, such as `\"90210\"`, to use that postal code without prompting. This option does not affect ACH debit payments or payments using an existing token.",
			InnerField: "postal_code",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "pay.prompts",
			Usage:      "Custom text-to-speech prompts keyed by payment collection step. The AI assistant merges its own card-number prompt into this map, matching on the same step keys.",
			InnerField: "prompts",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "pay.timeout-millis",
			Usage:      "Time in milliseconds to wait for DTMF input for each collection step. Omitted means the platform default (5000) applies. Increase this for slower entry, e.g. a 16-digit card number.",
			InnerField: "timeout_millis",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "pay.valid-card-types",
			Usage:      "Restricts accepted card numbers to the listed card types. When the caller enters a card number that does not match one of the listed types, Pay treats the input as invalid and re-prompts for the card number.",
			InnerField: "valid_card_types",
		},
	},
	"update-dynamic-variables": {
		&requestflag.InnerFlag[string]{
			Name:       "update-dynamic-variables.description",
			Usage:      "Description of the tool passed to the assistant, guiding when to call it and which variables to update.",
			InnerField: "description",
		},
		&requestflag.InnerFlag[string]{
			Name:       "update-dynamic-variables.name",
			Usage:      "The function name surfaced to the LLM. Must match the OpenAI function-name pattern `^[a-zA-Z0-9_-]+$` and be unique across the assistant's function, webhook, and client_side tools.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "update-dynamic-variables.updatable-variables",
			Usage:      "The dynamic variables the assistant is allowed to write. At least one is required.",
			InnerField: "updatable_variables",
		},
	},
	"vision": {
		&requestflag.InnerFlag[int64]{
			Name:       "vision.max-frame-age-secs",
			Usage:      "Frames received longer ago than this many seconds are not shown to the assistant, so it never describes a frozen or disconnected camera as live.",
			InnerField: "max_frame_age_secs",
		},
	},
})

var aiToolsList = cli.Command{
	Name:        "list",
	Usage:       "Retrieve a list of the custom AI tools configured on your account.",
	Description: "Retrieve a list of the custom AI tools configured on your account.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "filter-name",
			Usage:     "Filter results by filter name.",
			QueryPath: "filter[name]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-type",
			Usage:     "Filter results by filter type.",
			QueryPath: "filter[type]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "Page number to retrieve (1-based).",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "Number of items to return per page.",
			Default:   20,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleAIToolsList,
	HideHelpCommand: true,
}

var aiToolsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Permanently deletes the specified custom AI tool from your account.",
	Description: "Permanently deletes the specified custom AI tool from your account.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "tool-id",
			Required:  true,
			PathParam: "tool_id",
		},
	},
	Action:          handleAIToolsDelete,
	HideHelpCommand: true,
}

func handleAIToolsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIToolNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Tools.New(ctx, params, options...)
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
		Title:          "ai:tools create",
		Transform:      transform,
	})
}

func handleAIToolsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("tool-id") && len(unusedArgs) > 0 {
		cmd.Set("tool-id", unusedArgs[0])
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
	_, err = client.AI.Tools.Get(ctx, cmd.Value("tool-id").(string), options...)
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
		Title:          "ai:tools retrieve",
		Transform:      transform,
	})
}

func handleAIToolsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("tool-id") && len(unusedArgs) > 0 {
		cmd.Set("tool-id", unusedArgs[0])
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

	params := telnyx.AIToolUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Tools.Update(
		ctx,
		cmd.Value("tool-id").(string),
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
		Title:          "ai:tools update",
		Transform:      transform,
	})
}

func handleAIToolsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIToolListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.AI.Tools.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:tools list",
			Transform:      transform,
		})
	} else {
		iter := client.AI.Tools.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:tools list",
			Transform:      transform,
		})
	}
}

func handleAIToolsDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("tool-id") && len(unusedArgs) > 0 {
		cmd.Set("tool-id", unusedArgs[0])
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

	return client.AI.Tools.Delete(ctx, cmd.Value("tool-id").(string), options...)
}
