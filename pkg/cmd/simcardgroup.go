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

var simCardGroupsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Creates a new SIM card group and returns it. Groups let you apply shared\nsettings to a set of SIM cards.",
	Description: "Creates a new SIM card group and returns it. Groups let you apply shared\nsettings to a set of SIM cards.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "A user friendly name for the SIM card group.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "data-limit",
			Usage:    "Upper limit on the amount of data the SIM cards, within the group, can use.",
			BodyPath: "data_limit",
		},
	},
	Action:          handleSimCardGroupsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"data-limit": {
		&requestflag.InnerFlag[string]{
			Name:       "data-limit.amount",
			InnerField: "amount",
		},
		&requestflag.InnerFlag[string]{
			Name:       "data-limit.unit",
			InnerField: "unit",
		},
	},
})

var simCardGroupsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the details regarding a specific SIM card group",
	Description: "Returns the details regarding a specific SIM card group",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[bool]{
			Name:      "include-iccids",
			Usage:     "It includes a list of associated ICCIDs.",
			Default:   false,
			QueryPath: "include_iccids",
		},
	},
	Action:          handleSimCardGroupsRetrieve,
	HideHelpCommand: true,
}

var simCardGroupsUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:        "update",
	Usage:       "Updates the specified SIM card group's attributes and returns the updated group.",
	Description: "Updates the specified SIM card group's attributes and returns the updated group.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "data-limit",
			Usage:    "Upper limit on the amount of data the SIM cards, within the group, can use.",
			BodyPath: "data_limit",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "A user friendly name for the SIM card group.",
			BodyPath: "name",
		},
	},
	Action:          handleSimCardGroupsUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"data-limit": {
		&requestflag.InnerFlag[string]{
			Name:       "data-limit.amount",
			InnerField: "amount",
		},
		&requestflag.InnerFlag[string]{
			Name:       "data-limit.unit",
			InnerField: "unit",
		},
	},
})

var simCardGroupsList = cli.Command{
	Name:        "list",
	Usage:       "Get all SIM card groups belonging to the user that match the given filters.",
	Description: "Get all SIM card groups belonging to the user that match the given filters.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "filter-name",
			Usage:     "A valid SIM card group name.",
			QueryPath: "filter[name]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-private-wireless-gateway-id",
			Usage:     "A Private Wireless Gateway ID associated with the group.",
			QueryPath: "filter[private_wireless_gateway_id]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-wireless-blocklist-id",
			Usage:     "A Wireless Blocklist ID associated with the group.",
			QueryPath: "filter[wireless_blocklist_id]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "The page number to load.",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "The size of the page.",
			Default:   20,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleSimCardGroupsList,
	HideHelpCommand: true,
}

var simCardGroupsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Permanently deletes the specified SIM card group from your account.",
	Description: "Permanently deletes the specified SIM card group from your account.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleSimCardGroupsDelete,
	HideHelpCommand: true,
}

func handleSimCardGroupsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SimCardGroupNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SimCardGroups.New(ctx, params, options...)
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
		Title:          "sim-card-groups create",
		Transform:      transform,
	})
}

func handleSimCardGroupsRetrieve(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SimCardGroupGetParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SimCardGroups.Get(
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
		Title:          "sim-card-groups retrieve",
		Transform:      transform,
	})
}

func handleSimCardGroupsUpdate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SimCardGroupUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.SimCardGroups.Update(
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
		Title:          "sim-card-groups update",
		Transform:      transform,
	})
}

func handleSimCardGroupsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.SimCardGroupListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.SimCardGroups.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "sim-card-groups list",
			Transform:      transform,
		})
	} else {
		iter := client.SimCardGroups.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "sim-card-groups list",
			Transform:      transform,
		})
	}
}

func handleSimCardGroupsDelete(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.SimCardGroups.Delete(ctx, cmd.Value("id").(string), options...)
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
		Title:          "sim-card-groups delete",
		Transform:      transform,
	})
}
