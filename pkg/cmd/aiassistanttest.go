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

var aiAssistantsTestsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Creates a comprehensive test configuration for evaluating AI assistant\nperformance",
	Description: "Creates a comprehensive test configuration for evaluating AI assistant\nperformance",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "destination",
			Usage:    "The target destination for the test conversation. Use the assistant ID for `web_chat` (the default channel), or an E.164 phone number for `phone_call`.",
			Required: true,
			BodyPath: "destination",
		},
		&requestflag.Flag[string]{
			Name:     "instructions",
			Usage:    "Detailed instructions that define the test scenario and what the assistant should accomplish. This guides the test execution and evaluation.",
			Required: true,
			BodyPath: "instructions",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "A descriptive name for the assistant test. This will be used to identify the test in the UI and reports.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "rubric",
			Usage:    "Evaluation criteria used to assess the assistant's performance. Each rubric item contains a name and specific criteria for evaluation.",
			Required: true,
			BodyPath: "rubric",
		},
		&requestflag.Flag[string]{
			Name:     "description",
			Usage:    "Optional detailed description of what this test evaluates and its purpose. Helps team members understand the test's objectives.",
			BodyPath: "description",
		},
		&requestflag.Flag[int64]{
			Name:     "max-duration-seconds",
			Usage:    "Maximum duration in seconds that the test conversation should run before timing out. If not specified, uses system default timeout.",
			BodyPath: "max_duration_seconds",
		},
		&requestflag.Flag[string]{
			Name:     "telnyx-conversation-channel",
			Usage:    `Allowed values: "phone_call", "web_call", "sms_chat", "web_chat".`,
			BodyPath: "telnyx_conversation_channel",
		},
		&requestflag.Flag[string]{
			Name:     "test-suite",
			Usage:    "Optional test suite name to group related tests together. Useful for organizing tests by feature, team, or release cycle.",
			BodyPath: "test_suite",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAIAssistantsTestsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"rubric": {
		&requestflag.InnerFlag[string]{
			Name:       "rubric.criteria",
			Usage:      "Specific guidance on how to assess the assistant’s performance for this rubric item.",
			InnerField: "criteria",
		},
		&requestflag.InnerFlag[string]{
			Name:       "rubric.name",
			Usage:      "Label for the evaluation criterion, e.g., Empathy, Accuracy, Clarity.",
			InnerField: "name",
		},
	},
})

var aiAssistantsTestsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Retrieves detailed information about a specific assistant test",
	Description: "Retrieves detailed information about a specific assistant test",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "test-id",
			Required:  true,
			PathParam: "test_id",
		},
	},
	Action:          handleAIAssistantsTestsRetrieve,
	HideHelpCommand: true,
}

var aiAssistantsTestsUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:        "update",
	Usage:       "Updates an existing assistant test configuration with new settings",
	Description: "Updates an existing assistant test configuration with new settings",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "test-id",
			Required:  true,
			PathParam: "test_id",
		},
		&requestflag.Flag[string]{
			Name:     "description",
			Usage:    "Updated description of the test's purpose and evaluation criteria.",
			BodyPath: "description",
		},
		&requestflag.Flag[string]{
			Name:     "destination",
			Usage:    "Updated target destination for test conversations.",
			BodyPath: "destination",
		},
		&requestflag.Flag[string]{
			Name:     "instructions",
			Usage:    "Updated test scenario instructions and objectives.",
			BodyPath: "instructions",
		},
		&requestflag.Flag[int64]{
			Name:     "max-duration-seconds",
			Usage:    "Updated maximum test duration in seconds.",
			BodyPath: "max_duration_seconds",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Updated name for the assistant test. Must be unique and descriptive.",
			BodyPath: "name",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "rubric",
			Usage:    "Updated evaluation criteria for assessing assistant performance.",
			BodyPath: "rubric",
		},
		&requestflag.Flag[string]{
			Name:     "telnyx-conversation-channel",
			Usage:    `Allowed values: "phone_call", "web_call", "sms_chat", "web_chat".`,
			BodyPath: "telnyx_conversation_channel",
		},
		&requestflag.Flag[string]{
			Name:     "test-suite",
			Usage:    "Updated test suite assignment for better organization.",
			BodyPath: "test_suite",
		},
	},
	Action:          handleAIAssistantsTestsUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"rubric": {
		&requestflag.InnerFlag[string]{
			Name:       "rubric.criteria",
			Usage:      "Specific guidance on how to assess the assistant’s performance for this rubric item.",
			InnerField: "criteria",
		},
		&requestflag.InnerFlag[string]{
			Name:       "rubric.name",
			Usage:      "Label for the evaluation criterion, e.g., Empathy, Accuracy, Clarity.",
			InnerField: "name",
		},
	},
})

var aiAssistantsTestsList = cli.Command{
	Name:        "list",
	Usage:       "Retrieves a paginated list of assistant tests with optional filtering\ncapabilities",
	Description: "Retrieves a paginated list of assistant tests with optional filtering\ncapabilities\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "destination",
			Usage:     "Filter tests by destination (phone number, webhook URL, etc.)",
			QueryPath: "destination",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			QueryPath: "page[size]",
		},
		&requestflag.Flag[string]{
			Name:      "telnyx-conversation-channel",
			Usage:     "Filter tests by communication channel (e.g., 'web_chat', 'sms')",
			QueryPath: "telnyx_conversation_channel",
		},
		&requestflag.Flag[string]{
			Name:      "test-suite",
			Usage:     "Filter tests by test suite name",
			QueryPath: "test_suite",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleAIAssistantsTestsList,
	HideHelpCommand: true,
}

var aiAssistantsTestsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Permanently removes an assistant test and all associated data",
	Description: "Permanently removes an assistant test and all associated data",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "test-id",
			Required:  true,
			PathParam: "test_id",
		},
	},
	Action:          handleAIAssistantsTestsDelete,
	HideHelpCommand: true,
}

func handleAIAssistantsTestsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIAssistantTestNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Assistants.Tests.New(ctx, params, options...)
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
		Title:          "ai:assistants:tests create",
		Transform:      transform,
	})
}

func handleAIAssistantsTestsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("test-id") && len(unusedArgs) > 0 {
		cmd.Set("test-id", unusedArgs[0])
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
	_, err = client.AI.Assistants.Tests.Get(ctx, cmd.Value("test-id").(string), options...)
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
		Title:          "ai:assistants:tests retrieve",
		Transform:      transform,
	})
}

func handleAIAssistantsTestsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("test-id") && len(unusedArgs) > 0 {
		cmd.Set("test-id", unusedArgs[0])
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

	params := telnyx.AIAssistantTestUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Assistants.Tests.Update(
		ctx,
		cmd.Value("test-id").(string),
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
		Title:          "ai:assistants:tests update",
		Transform:      transform,
	})
}

func handleAIAssistantsTestsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AIAssistantTestListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.AI.Assistants.Tests.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:assistants:tests list",
			Transform:      transform,
		})
	} else {
		iter := client.AI.Assistants.Tests.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:assistants:tests list",
			Transform:      transform,
		})
	}
}

func handleAIAssistantsTestsDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("test-id") && len(unusedArgs) > 0 {
		cmd.Set("test-id", unusedArgs[0])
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

	return client.AI.Assistants.Tests.Delete(ctx, cmd.Value("test-id").(string), options...)
}
