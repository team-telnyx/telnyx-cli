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

var simCardsActionsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "This API fetches detailed information about a SIM card action to follow-up on an\nexisting asynchronous operation.",
	Description: "This API fetches detailed information about a SIM card action to follow-up on an\nexisting asynchronous operation.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleSimCardsActionsRetrieve,
	HideHelpCommand: true,
}

var simCardsActionsList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "This API lists a paginated collection of SIM card actions. It enables exploring\na collection of existing asynchronous operations using specific filters.",
	Description: "This API lists a paginated collection of SIM card actions. It enables exploring\na collection of existing asynchronous operations using specific filters.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter for SIM card actions (deepObject style). Originally: filter[sim_card_id], filter[status], filter[bulk_sim_card_action_id], filter[action_type]",
			QueryPath: "filter",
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
	Action:          handleSimCardsActionsList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[string]{
			Name:       "filter.action-type",
			Usage:      "Filter by action type.",
			InnerField: "action_type",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.bulk-sim-card-action-id",
			Usage:      "Filter by a bulk SIM card action ID.",
			InnerField: "bulk_sim_card_action_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.sim-card-id",
			Usage:      "A valid SIM card ID.",
			InnerField: "sim_card_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.status",
			Usage:      "Filter by a specific status of the resource's lifecycle.",
			InnerField: "status",
		},
	},
})

var simCardsActionsBulkDisableVoice = cli.Command{
	Name:        "bulk-disable-voice",
	Usage:       "This API triggers an asynchronous operation to disable voice on SIM cards\nbelonging to a specified SIM Card Group.<br/> For each SIM Card a SIM Card\nAction will be generated. The status of the SIM Card Actions can be followed\nthrough the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Description: "This API triggers an asynchronous operation to disable voice on SIM cards\nbelonging to a specified SIM Card Group.<br/> For each SIM Card a SIM Card\nAction will be generated. The status of the SIM Card Actions can be followed\nthrough the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.\n\nThe overall status of the Bulk SIM Card Action can be followed through the\n[List Bulk SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-bulk-sim-card-actions)\nAPI.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "sim-card-group-id",
			Required: true,
			BodyPath: "sim_card_group_id",
		},
	},
	Action:          handleSimCardsActionsBulkDisableVoice,
	HideHelpCommand: true,
}

var simCardsActionsBulkEnableVoice = cli.Command{
	Name:        "bulk-enable-voice",
	Usage:       "This API triggers an asynchronous operation to enable voice on SIM cards\nbelonging to a specified SIM Card Group.<br/> For each SIM Card a SIM Card\nAction will be generated. The status of the SIM Card Actions can be followed\nthrough the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Description: "This API triggers an asynchronous operation to enable voice on SIM cards\nbelonging to a specified SIM Card Group.<br/> For each SIM Card a SIM Card\nAction will be generated. The status of the SIM Card Actions can be followed\nthrough the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.\n\nThe overall status of the Bulk SIM Card Action can be followed through the\n[List Bulk SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-bulk-sim-card-actions)\nAPI.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "sim-card-group-id",
			Required: true,
			BodyPath: "sim_card_group_id",
		},
		&requestflag.Flag[string]{
			Name:     "connection-id",
			Usage:    "The identifier of the Mobile Voice Connection to associate with the SIM cards. The connection must be owned by the same user and of type <code>mobile_voice</code>. If omitted, a default Mobile Voice Connection is created and assigned automatically.",
			BodyPath: "connection_id",
		},
	},
	Action:          handleSimCardsActionsBulkEnableVoice,
	HideHelpCommand: true,
}

var simCardsActionsBulkSetPublicIPs = cli.Command{
	Name:        "bulk-set-public-ips",
	Usage:       "This API triggers an asynchronous operation to set a public IP for each of the\nspecified SIM cards.<br/> For each SIM Card a SIM Card Action will be generated.\nThe status of the SIM Card Action can be followed through the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Description: "This API triggers an asynchronous operation to set a public IP for each of the\nspecified SIM cards.<br/> For each SIM Card a SIM Card Action will be generated.\nThe status of the SIM Card Action can be followed through the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]string]{
			Name:     "sim-card-id",
			Required: true,
			BodyPath: "sim_card_ids",
		},
	},
	Action:          handleSimCardsActionsBulkSetPublicIPs,
	HideHelpCommand: true,
}

var simCardsActionsDisable = cli.Command{
	Name:        "disable",
	Usage:       "This API disables a SIM card, disconnecting it from the network and making it\nimpossible to consume data.<br/> The API will trigger an asynchronous operation\ncalled a SIM Card Action. Transitioning to the disabled state may take a period\nof time. The status of the SIM Card Action can be followed through the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Description: "This API disables a SIM card, disconnecting it from the network and making it\nimpossible to consume data.<br/> The API will trigger an asynchronous operation\ncalled a SIM Card Action. Transitioning to the disabled state may take a period\nof time. The status of the SIM Card Action can be followed through the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleSimCardsActionsDisable,
	HideHelpCommand: true,
}

var simCardsActionsDisableVoice = cli.Command{
	Name:        "disable-voice",
	Usage:       "This API disables voice calling on a SIM card. The SIM card will no longer be\nable to make or receive calls.<br/> The API will trigger an asynchronous\noperation called a SIM Card Action. The status of the SIM Card Action can be\nfollowed through the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Description: "This API disables voice calling on a SIM card. The SIM card will no longer be\nable to make or receive calls.<br/> The API will trigger an asynchronous\noperation called a SIM Card Action. The status of the SIM Card Action can be\nfollowed through the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleSimCardsActionsDisableVoice,
	HideHelpCommand: true,
}

var simCardsActionsEnable = cli.Command{
	Name:        "enable",
	Usage:       "This API enables a SIM card, connecting it to the network and making it possible\nto consume data.<br/> To enable a SIM card, it must be associated with a SIM\ncard group.<br/> The API will trigger an asynchronous operation called a SIM\nCard Action. Transitioning to the enabled state may take a period of time. The\nstatus of the SIM Card Action can be followed through the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Description: "This API enables a SIM card, connecting it to the network and making it possible\nto consume data.<br/> To enable a SIM card, it must be associated with a SIM\ncard group.<br/> The API will trigger an asynchronous operation called a SIM\nCard Action. Transitioning to the enabled state may take a period of time. The\nstatus of the SIM Card Action can be followed through the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleSimCardsActionsEnable,
	HideHelpCommand: true,
}

var simCardsActionsEnableVoice = cli.Command{
	Name:        "enable-voice",
	Usage:       "This API enables voice calling on a SIM card. When a <code>connection_id</code>\nis provided, the SIM is associated with the specified Mobile Voice Connection.\nThe connection must be owned by the same user and of type\n<code>mobile_voice</code>.<br/> The API will trigger an asynchronous operation\ncalled a SIM Card Action. The status of the SIM Card Action can be followed\nthrough the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Description: "This API enables voice calling on a SIM card. When a <code>connection_id</code>\nis provided, the SIM is associated with the specified Mobile Voice Connection.\nThe connection must be owned by the same user and of type\n<code>mobile_voice</code>.<br/> The API will trigger an asynchronous operation\ncalled a SIM Card Action. The status of the SIM Card Action can be followed\nthrough the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "connection-id",
			Usage:    "The identifier of the Mobile Voice Connection to associate with this SIM card. The connection must be owned by the same user and of type <code>mobile_voice</code>. If omitted, a default Mobile Voice Connection is created and assigned automatically.",
			BodyPath: "connection_id",
		},
	},
	Action:          handleSimCardsActionsEnableVoice,
	HideHelpCommand: true,
}

var simCardsActionsRemovePublicIP = cli.Command{
	Name:        "remove-public-ip",
	Usage:       "This API removes an existing public IP from a SIM card. <br/><br/> The API will\ntrigger an asynchronous operation called a SIM Card Action. The status of the\nSIM Card Action can be followed through the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Description: "This API removes an existing public IP from a SIM card. <br/><br/> The API will\ntrigger an asynchronous operation called a SIM Card Action. The status of the\nSIM Card Action can be followed through the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleSimCardsActionsRemovePublicIP,
	HideHelpCommand: true,
}

var simCardsActionsSetPublicIP = cli.Command{
	Name:        "set-public-ip",
	Usage:       "This API makes a SIM card reachable on the public internet by mapping a random\npublic IP to the SIM card. <br/><br/> The API will trigger an asynchronous\noperation called a SIM Card Action. The status of the SIM Card Action can be\nfollowed through the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI. <br/><br/> Setting a Public IP to a SIM Card incurs a charge and will only\nsucceed if the account has sufficient funds.",
	Description: "This API makes a SIM card reachable on the public internet by mapping a random\npublic IP to the SIM card. <br/><br/> The API will trigger an asynchronous\noperation called a SIM Card Action. The status of the SIM Card Action can be\nfollowed through the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI. <br/><br/> Setting a Public IP to a SIM Card incurs a charge and will only\nsucceed if the account has sufficient funds.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "region-code",
			Usage:     "The code of the region where the public IP should be assigned. A list of available regions can be found at the regions endpoint",
			QueryPath: "region_code",
		},
	},
	Action:          handleSimCardsActionsSetPublicIP,
	HideHelpCommand: true,
}

var simCardsActionsSetStandby = cli.Command{
	Name:        "set-standby",
	Usage:       "The SIM card will be able to connect to the network once the process to set it\nto standby has been completed, thus making it possible to consume data.<br/> To\nset a SIM card to standby, it must be associated with SIM card group.<br/> The\nAPI will trigger an asynchronous operation called a SIM Card Action.\nTransitioning to the standby state may take a period of time. The status of the\nSIM Card Action can be followed through the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Description: "The SIM card will be able to connect to the network once the process to set it\nto standby has been completed, thus making it possible to consume data.<br/> To\nset a SIM card to standby, it must be associated with SIM card group.<br/> The\nAPI will trigger an asynchronous operation called a SIM Card Action.\nTransitioning to the standby state may take a period of time. The status of the\nSIM Card Action can be followed through the\n[List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)\nAPI.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleSimCardsActionsSetStandby,
	HideHelpCommand: true,
}

var simCardsActionsValidateRegistrationCodes = cli.Command{
	Name:        "validate-registration-codes",
	Usage:       "It validates whether SIM card registration codes are valid or not.",
	Description: "It validates whether SIM card registration codes are valid or not.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]string]{
			Name:     "registration-code",
			BodyPath: "registration_codes",
		},
	},
	Action:          handleSimCardsActionsValidateRegistrationCodes,
	HideHelpCommand: true,
}

func handleSimCardsActionsRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.SimCards.Actions.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "sim-cards:actions retrieve",
		Transform:      transform,
	})
}

func handleSimCardsActionsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SimCardActionListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.SimCards.Actions.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "sim-cards:actions list",
			Transform:      transform,
		})
	} else {
		iter := client.SimCards.Actions.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "sim-cards:actions list",
			Transform:      transform,
		})
	}
}

func handleSimCardsActionsBulkDisableVoice(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SimCardActionBulkDisableVoiceParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SimCards.Actions.BulkDisableVoice(ctx, params, options...)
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
		Title:          "sim-cards:actions bulk-disable-voice",
		Transform:      transform,
	})
}

func handleSimCardsActionsBulkEnableVoice(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SimCardActionBulkEnableVoiceParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SimCards.Actions.BulkEnableVoice(ctx, params, options...)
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
		Title:          "sim-cards:actions bulk-enable-voice",
		Transform:      transform,
	})
}

func handleSimCardsActionsBulkSetPublicIPs(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SimCardActionBulkSetPublicIPsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SimCards.Actions.BulkSetPublicIPs(ctx, params, options...)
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
		Title:          "sim-cards:actions bulk-set-public-ips",
		Transform:      transform,
	})
}

func handleSimCardsActionsDisable(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.SimCards.Actions.Disable(ctx, cmd.Value("id").(string), options...)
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
		Title:          "sim-cards:actions disable",
		Transform:      transform,
	})
}

func handleSimCardsActionsDisableVoice(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.SimCards.Actions.DisableVoice(ctx, cmd.Value("id").(string), options...)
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
		Title:          "sim-cards:actions disable-voice",
		Transform:      transform,
	})
}

func handleSimCardsActionsEnable(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.SimCards.Actions.Enable(ctx, cmd.Value("id").(string), options...)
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
		Title:          "sim-cards:actions enable",
		Transform:      transform,
	})
}

func handleSimCardsActionsEnableVoice(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.SimCardActionEnableVoiceParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SimCards.Actions.EnableVoice(
		ctx,
		cmd.Value("id").(string),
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
		Title:          "sim-cards:actions enable-voice",
		Transform:      transform,
	})
}

func handleSimCardsActionsRemovePublicIP(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.SimCards.Actions.RemovePublicIP(ctx, cmd.Value("id").(string), options...)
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
		Title:          "sim-cards:actions remove-public-ip",
		Transform:      transform,
	})
}

func handleSimCardsActionsSetPublicIP(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SimCardActionSetPublicIPParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SimCards.Actions.SetPublicIP(
		ctx,
		cmd.Value("id").(string),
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
		Title:          "sim-cards:actions set-public-ip",
		Transform:      transform,
	})
}

func handleSimCardsActionsSetStandby(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.SimCards.Actions.SetStandby(ctx, cmd.Value("id").(string), options...)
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
		Title:          "sim-cards:actions set-standby",
		Transform:      transform,
	})
}

func handleSimCardsActionsValidateRegistrationCodes(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SimCardActionValidateRegistrationCodesParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SimCards.Actions.ValidateRegistrationCodes(ctx, params, options...)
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
		Title:          "sim-cards:actions validate-registration-codes",
		Transform:      transform,
	})
}
