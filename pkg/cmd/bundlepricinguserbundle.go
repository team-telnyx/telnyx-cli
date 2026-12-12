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

var bundlePricingUserBundlesCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Creates multiple user bundles for the user.",
	Description: "Creates multiple user bundles for the user.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "idempotency-key",
			Usage:    "Idempotency key for the request. Can be any UUID, but should always be unique for each request.",
			BodyPath: "idempotency_key",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "item",
			BodyPath: "items",
		},
		&requestflag.Flag[string]{
			Name:       "authorization-bearer",
			Usage:      "Authenticates the request with your Telnyx API V2 KEY",
			HeaderPath: "authorization_bearer",
		},
	},
	Action:          handleBundlePricingUserBundlesCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"item": {
		&requestflag.InnerFlag[string]{
			Name:       "item.billing-bundle-id",
			Usage:      "Quantity of user bundles to order.",
			InnerField: "billing_bundle_id",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "item.quantity",
			Usage:      "Quantity of user bundles to order.",
			InnerField: "quantity",
		},
	},
})

var bundlePricingUserBundlesRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the details of a single user bundle on your account by its ID.",
	Description: "Returns the details of a single user bundle on your account by its ID.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "user-bundle-id",
			Usage:     "User bundle's ID, this is used to identify the user bundle in the API.",
			Required:  true,
			PathParam: "user_bundle_id",
		},
		&requestflag.Flag[string]{
			Name:       "authorization-bearer",
			Usage:      "Authenticates the request with your Telnyx API V2 KEY",
			HeaderPath: "authorization_bearer",
		},
	},
	Action:          handleBundlePricingUserBundlesRetrieve,
	HideHelpCommand: true,
}

var bundlePricingUserBundlesList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "Returns a paginated list of the bundles active on your account, with support for\nfiltering.",
	Description: "Returns a paginated list of the bundles active on your account, with support for\nfiltering.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Supports filtering by country_iso and resource. Examples: filter[country_iso]=US or filter[resource]=+15617819942",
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
		&requestflag.Flag[string]{
			Name:       "authorization-bearer",
			Usage:      "Authenticates the request with your Telnyx API V2 KEY",
			HeaderPath: "authorization_bearer",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleBundlePricingUserBundlesList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[[]string]{
			Name:       "filter.country-iso",
			Usage:      "Filter by country code.",
			InnerField: "country_iso",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "filter.resource",
			Usage:      "Filter by resource.",
			InnerField: "resource",
		},
	},
})

var bundlePricingUserBundlesDeactivate = cli.Command{
	Name:        "deactivate",
	Usage:       "Deactivates the specified user bundle on your account and returns the\ndeactivated bundle.",
	Description: "Deactivates the specified user bundle on your account and returns the\ndeactivated bundle.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "user-bundle-id",
			Usage:     "User bundle's ID, this is used to identify the user bundle in the API.",
			Required:  true,
			PathParam: "user_bundle_id",
		},
		&requestflag.Flag[string]{
			Name:       "authorization-bearer",
			Usage:      "Authenticates the request with your Telnyx API V2 KEY",
			HeaderPath: "authorization_bearer",
		},
	},
	Action:          handleBundlePricingUserBundlesDeactivate,
	HideHelpCommand: true,
}

var bundlePricingUserBundlesListResources = cli.Command{
	Name:        "list-resources",
	Usage:       "Retrieves the resources of a user bundle by its ID.",
	Description: "Retrieves the resources of a user bundle by its ID.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "user-bundle-id",
			Usage:     "User bundle's ID, this is used to identify the user bundle in the API.",
			Required:  true,
			PathParam: "user_bundle_id",
		},
		&requestflag.Flag[string]{
			Name:       "authorization-bearer",
			Usage:      "Authenticates the request with your Telnyx API V2 KEY",
			HeaderPath: "authorization_bearer",
		},
	},
	Action:          handleBundlePricingUserBundlesListResources,
	HideHelpCommand: true,
}

var bundlePricingUserBundlesListUnused = requestflag.WithInnerFlags(cli.Command{
	Name:        "list-unused",
	Usage:       "Returns all user bundles that aren't in use.",
	Description: "Returns all user bundles that aren't in use.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Supports filtering by country_iso and resource. Examples: filter[country_iso]=US or filter[resource]=+15617819942",
			QueryPath: "filter",
		},
		&requestflag.Flag[string]{
			Name:       "authorization-bearer",
			Usage:      "Authenticates the request with your Telnyx API V2 KEY",
			HeaderPath: "authorization_bearer",
		},
	},
	Action:          handleBundlePricingUserBundlesListUnused,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[[]string]{
			Name:       "filter.country-iso",
			Usage:      "Filter by country code.",
			InnerField: "country_iso",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "filter.resource",
			Usage:      "Filter by resource.",
			InnerField: "resource",
		},
	},
})

func handleBundlePricingUserBundlesCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.BundlePricingUserBundleNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.BundlePricing.UserBundles.New(ctx, params, options...)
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
		Title:          "bundle-pricing:user-bundles create",
		Transform:      transform,
	})
}

func handleBundlePricingUserBundlesRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("user-bundle-id") && len(unusedArgs) > 0 {
		cmd.Set("user-bundle-id", unusedArgs[0])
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

	params := telnyx.BundlePricingUserBundleGetParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.BundlePricing.UserBundles.Get(
		ctx,
		cmd.Value("user-bundle-id").(string),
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
		Title:          "bundle-pricing:user-bundles retrieve",
		Transform:      transform,
	})
}

func handleBundlePricingUserBundlesList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.BundlePricingUserBundleListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.BundlePricing.UserBundles.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "bundle-pricing:user-bundles list",
			Transform:      transform,
		})
	} else {
		iter := client.BundlePricing.UserBundles.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "bundle-pricing:user-bundles list",
			Transform:      transform,
		})
	}
}

func handleBundlePricingUserBundlesDeactivate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("user-bundle-id") && len(unusedArgs) > 0 {
		cmd.Set("user-bundle-id", unusedArgs[0])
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

	params := telnyx.BundlePricingUserBundleDeactivateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.BundlePricing.UserBundles.Deactivate(
		ctx,
		cmd.Value("user-bundle-id").(string),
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
		Title:          "bundle-pricing:user-bundles deactivate",
		Transform:      transform,
	})
}

func handleBundlePricingUserBundlesListResources(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("user-bundle-id") && len(unusedArgs) > 0 {
		cmd.Set("user-bundle-id", unusedArgs[0])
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

	params := telnyx.BundlePricingUserBundleListResourcesParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.BundlePricing.UserBundles.ListResources(
		ctx,
		cmd.Value("user-bundle-id").(string),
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
		Title:          "bundle-pricing:user-bundles list-resources",
		Transform:      transform,
	})
}

func handleBundlePricingUserBundlesListUnused(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.BundlePricingUserBundleListUnusedParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.BundlePricing.UserBundles.ListUnused(ctx, params, options...)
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
		Title:          "bundle-pricing:user-bundles list-unused",
		Transform:      transform,
	})
}
