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

var aiAssistantsScheduledEventsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Create a scheduled event for an assistant",
	Description: "Create a scheduled event for an assistant",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "assistant-id",
			Required:  true,
			PathParam: "assistant_id",
		},
		&requestflag.Flag[any]{
			Name:     "scheduled-at-fixed-datetime",
			Usage:    "The datetime at which the event should be scheduled. Formatted as ISO 8601.",
			Required: true,
			BodyPath: "scheduled_at_fixed_datetime",
		},
		&requestflag.Flag[string]{
			Name:     "telnyx-agent-target",
			Usage:    "The phone number, SIP URI, to schedule the call or text from.",
			Required: true,
			BodyPath: "telnyx_agent_target",
		},
		&requestflag.Flag[string]{
			Name:     "telnyx-conversation-channel",
			Usage:    `Allowed values: "phone_call", "sms_chat".`,
			Required: true,
			BodyPath: "telnyx_conversation_channel",
		},
		&requestflag.Flag[string]{
			Name:     "telnyx-end-user-target",
			Usage:    "The phone number, SIP URI, to schedule the call or text to.",
			Required: true,
			BodyPath: "telnyx_end_user_target",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "call-settings",
			Usage:    "Per-call telephony overrides applied when a scheduled phone-call event\ndispatches. Phone-call events only. New per-call dispatch options should be\nadded here rather than as top-level event fields.",
			BodyPath: "call_settings",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "conversation-metadata",
			Usage:    "Metadata associated with the conversation. Telnyx provides several pieces of metadata, but customers can also add their own.",
			BodyPath: "conversation_metadata",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "dynamic-variables",
			Usage:    "A map of dynamic variable names to values. These variables can be referenced in the assistant's instructions and messages using {{variable_name}} syntax.",
			BodyPath: "dynamic_variables",
		},
		&requestflag.Flag[int64]{
			Name:     "max-retries-client-errors",
			Usage:    "Configure number of retries on client errors: busy, no-answer, failed, canceled (caller hung up before the callee answered)",
			Default:  0,
			BodyPath: "max_retries_client_errors",
		},
		&requestflag.Flag[int64]{
			Name:     "retry-interval-secs",
			BodyPath: "retry_interval_secs",
		},
		&requestflag.Flag[string]{
			Name:     "text",
			Usage:    "Required for sms scheduled events. The text to be sent to the end user.",
			BodyPath: "text",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAIAssistantsScheduledEventsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"call-settings": {
		&requestflag.InnerFlag[string]{
			Name:       "call-settings.sip-region",
			Usage:      "SIP region passed to Telnyx when initiating an outbound call. Values\nmatch the Telnyx TeXML `SipRegion` parameter exactly. Telnyx defaults to\n`US` when omitted.",
			InnerField: "sip_region",
		},
	},
})

var aiAssistantsScheduledEventsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the details of a single scheduled event configured for the specified\nassistant.",
	Description: "Returns the details of a single scheduled event configured for the specified\nassistant.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "assistant-id",
			Required:  true,
			PathParam: "assistant_id",
		},
		&requestflag.Flag[string]{
			Name:      "event-id",
			Required:  true,
			PathParam: "event_id",
		},
	},
	Action:          handleAIAssistantsScheduledEventsRetrieve,
	HideHelpCommand: true,
}

var aiAssistantsScheduledEventsList = cli.Command{
	Name:        "list",
	Usage:       "Get scheduled events for an assistant with pagination and filtering",
	Description: "Get scheduled events for an assistant with pagination and filtering\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "assistant-id",
			Required:  true,
			PathParam: "assistant_id",
		},
		&requestflag.Flag[string]{
			Name:      "conversation-channel",
			Usage:     `Allowed values: "phone_call", "sms_chat".`,
			QueryPath: "conversation_channel",
		},
		&requestflag.Flag[any]{
			Name:      "from-date",
			Usage:     "Start of the date range filter (inclusive, ISO 8601).",
			QueryPath: "from_date",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			QueryPath: "page[size]",
		},
		&requestflag.Flag[any]{
			Name:      "to-date",
			Usage:     "End of the date range filter (inclusive, ISO 8601).",
			QueryPath: "to_date",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleAIAssistantsScheduledEventsList,
	HideHelpCommand: true,
}

var aiAssistantsScheduledEventsDelete = cli.Command{
	Name:        "delete",
	Usage:       "If the event is pending, this will cancel the event. Otherwise, this will simply\nremove the record of the event.",
	Description: "If the event is pending, this will cancel the event. Otherwise, this will simply\nremove the record of the event.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "assistant-id",
			Required:  true,
			PathParam: "assistant_id",
		},
		&requestflag.Flag[string]{
			Name:      "event-id",
			Required:  true,
			PathParam: "event_id",
		},
	},
	Action:          handleAIAssistantsScheduledEventsDelete,
	HideHelpCommand: true,
}

func handleAIAssistantsScheduledEventsCreate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("assistant-id") && len(unusedArgs) > 0 {
		cmd.Set("assistant-id", unusedArgs[0])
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

	params := telnyx.AIAssistantScheduledEventNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Assistants.ScheduledEvents.New(
		ctx,
		cmd.Value("assistant-id").(string),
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
		Title:          "ai:assistants:scheduled-events create",
		Transform:      transform,
	})
}

func handleAIAssistantsScheduledEventsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("event-id") && len(unusedArgs) > 0 {
		cmd.Set("event-id", unusedArgs[0])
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

	params := telnyx.AIAssistantScheduledEventGetParams{
		AssistantID: cmd.Value("assistant-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Assistants.ScheduledEvents.Get(
		ctx,
		cmd.Value("event-id").(string),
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
		Title:          "ai:assistants:scheduled-events retrieve",
		Transform:      transform,
	})
}

func handleAIAssistantsScheduledEventsList(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("assistant-id") && len(unusedArgs) > 0 {
		cmd.Set("assistant-id", unusedArgs[0])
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

	params := telnyx.AIAssistantScheduledEventListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.AI.Assistants.ScheduledEvents.List(
			ctx,
			cmd.Value("assistant-id").(string),
			params,
			options...,
		)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:assistants:scheduled-events list",
			Transform:      transform,
		})
	} else {
		iter := client.AI.Assistants.ScheduledEvents.ListAutoPaging(
			ctx,
			cmd.Value("assistant-id").(string),
			params,
			options...,
		)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:assistants:scheduled-events list",
			Transform:      transform,
		})
	}
}

func handleAIAssistantsScheduledEventsDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("event-id") && len(unusedArgs) > 0 {
		cmd.Set("event-id", unusedArgs[0])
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

	params := telnyx.AIAssistantScheduledEventDeleteParams{
		AssistantID: cmd.Value("assistant-id").(string),
	}

	return client.AI.Assistants.ScheduledEvents.Delete(
		ctx,
		cmd.Value("event-id").(string),
		params,
		options...,
	)
}
