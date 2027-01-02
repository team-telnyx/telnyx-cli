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

var oauthClientsCreate = cli.Command{
	Name:        "create",
	Usage:       "Creates a new OAuth client on your account for authenticating third-party\nintegrations, and returns the created client.",
	Description: "Creates a new OAuth client on your account for authenticating third-party\nintegrations, and returns the created client.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]string]{
			Name:     "allowed-grant-type",
			Usage:    "List of allowed OAuth grant types",
			Required: true,
			BodyPath: "allowed_grant_types",
		},
		&requestflag.Flag[[]string]{
			Name:     "allowed-scope",
			Usage:    "List of allowed OAuth scopes",
			Required: true,
			BodyPath: "allowed_scopes",
		},
		&requestflag.Flag[string]{
			Name:     "client-type",
			Usage:    "OAuth client type",
			Required: true,
			BodyPath: "client_type",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "The name of the OAuth client",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[string]{
			Name:     "logo-uri",
			Usage:    "URL of the client logo",
			BodyPath: "logo_uri",
		},
		&requestflag.Flag[string]{
			Name:     "policy-uri",
			Usage:    "URL of the client's privacy policy",
			BodyPath: "policy_uri",
		},
		&requestflag.Flag[[]string]{
			Name:     "redirect-uris",
			Usage:    "List of redirect URIs (required for authorization_code flow)",
			Default:  []string{},
			BodyPath: "redirect_uris",
		},
		&requestflag.Flag[bool]{
			Name:     "require-pkce",
			Usage:    "Whether PKCE (Proof Key for Code Exchange) is required for this client",
			Default:  false,
			BodyPath: "require_pkce",
		},
		&requestflag.Flag[string]{
			Name:     "tos-uri",
			Usage:    "URL of the client's terms of service",
			BodyPath: "tos_uri",
		},
	},
	Action:          handleOAuthClientsCreate,
	HideHelpCommand: true,
}

var oauthClientsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the details of a single OAuth client on your account by its ID.",
	Description: "Returns the details of a single OAuth client on your account by its ID.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleOAuthClientsRetrieve,
	HideHelpCommand: true,
}

var oauthClientsUpdate = cli.Command{
	Name:        "update",
	Usage:       "Updates the specified OAuth client's configuration and returns the updated\nclient.",
	Description: "Updates the specified OAuth client's configuration and returns the updated\nclient.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]string]{
			Name:     "allowed-grant-type",
			Usage:    "List of allowed OAuth grant types",
			BodyPath: "allowed_grant_types",
		},
		&requestflag.Flag[[]string]{
			Name:     "allowed-scope",
			Usage:    "List of allowed OAuth scopes",
			BodyPath: "allowed_scopes",
		},
		&requestflag.Flag[string]{
			Name:     "logo-uri",
			Usage:    "URL of the client logo",
			BodyPath: "logo_uri",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "The name of the OAuth client",
			BodyPath: "name",
		},
		&requestflag.Flag[string]{
			Name:     "policy-uri",
			Usage:    "URL of the client's privacy policy",
			BodyPath: "policy_uri",
		},
		&requestflag.Flag[[]string]{
			Name:     "redirect-uris",
			Usage:    "List of redirect URIs",
			BodyPath: "redirect_uris",
		},
		&requestflag.Flag[bool]{
			Name:     "require-pkce",
			Usage:    "Whether PKCE (Proof Key for Code Exchange) is required for this client",
			BodyPath: "require_pkce",
		},
		&requestflag.Flag[string]{
			Name:     "tos-uri",
			Usage:    "URL of the client's terms of service",
			BodyPath: "tos_uri",
		},
	},
	Action:          handleOAuthClientsUpdate,
	HideHelpCommand: true,
}

var oauthClientsList = cli.Command{
	Name:        "list",
	Usage:       "Retrieve a paginated list of OAuth clients for the authenticated user",
	Description: "Retrieve a paginated list of OAuth clients for the authenticated user\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "filter-allowed-grant-types-contains",
			Usage:     "Filter by allowed grant type",
			QueryPath: "filter[allowed_grant_types][contains]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-client-id",
			Usage:     "Filter by client ID",
			QueryPath: "filter[client_id]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-client-type",
			Usage:     "Filter by client type",
			QueryPath: "filter[client_type]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-name",
			Usage:     "Filter by exact client name",
			QueryPath: "filter[name]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-name-contains",
			Usage:     "Filter by client name containing text",
			QueryPath: "filter[name][contains]",
		},
		&requestflag.Flag[bool]{
			Name:      "filter-verified",
			Usage:     "Filter by verification status",
			QueryPath: "filter[verified]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "Page number",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "Number of results per page",
			Default:   20,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleOAuthClientsList,
	HideHelpCommand: true,
}

var oauthClientsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Permanently deletes the specified OAuth client from your account.",
	Description: "Permanently deletes the specified OAuth client from your account.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleOAuthClientsDelete,
	HideHelpCommand: true,
}

func handleOAuthClientsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.OAuthClientNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.OAuthClients.New(ctx, params, options...)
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
		Title:          "oauth-clients create",
		Transform:      transform,
	})
}

func handleOAuthClientsRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.OAuthClients.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "oauth-clients retrieve",
		Transform:      transform,
	})
}

func handleOAuthClientsUpdate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.OAuthClientUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.OAuthClients.Update(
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
		Title:          "oauth-clients update",
		Transform:      transform,
	})
}

func handleOAuthClientsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.OAuthClientListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.OAuthClients.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "oauth-clients list",
			Transform:      transform,
		})
	} else {
		iter := client.OAuthClients.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "oauth-clients list",
			Transform:      transform,
		})
	}
}

func handleOAuthClientsDelete(ctx context.Context, cmd *cli.Command) error {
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

	return client.OAuthClients.Delete(ctx, cmd.Value("id").(string), options...)
}
