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

var iamAPIKeysList = cli.Command{
	Name:        "list",
	Usage:       "Lists the API keys of every user of the organization, the owner's included,\nnewest first, with each key's user, status, and when it was last used. Deleted\nkeys and the keys of blocked users are not listed. API keys are created in\nMission Control Portal or at `POST /v2/api_keys`, and a key's value is never\nreturned here.",
	Description: "Lists the API keys of every user of the organization, the owner's included,\nnewest first, with each key's user, status, and when it was last used. Deleted\nkeys and the keys of blocked users are not listed. API keys are created in\nMission Control Portal or at `POST /v2/api_keys`, and a key's value is never\nreturned here.\n\nIts action is `organization_api_keys.read`. The organization owner can always\ncall this endpoint. Once the organization has enabled IAM, so can a user whose\nroles allow the action. Service account tokens get `403`.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]string]{
			Name:      "filter-status",
			Usage:     "Keeps the keys with these statuses. One value, or several separated by commas.",
			QueryPath: "filter[status]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-status-ne",
			Usage:     "Leaves out the keys with this status.",
			QueryPath: "filter[status][ne]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-user-id",
			Usage:     "Keeps the keys of this user.",
			QueryPath: "filter[user_id]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "The page to return, counting from 1.",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "The number of results per page.",
			Default:   25,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleIamAPIKeysList,
	HideHelpCommand: true,
}

var iamAPIKeysDelete = cli.Command{
	Name:        "delete",
	Usage:       "Deletes an API key of any user of the organization, which revokes it for good.\nThe response shows the key as it was just before the deletion.",
	Description: "Deletes an API key of any user of the organization, which revokes it for good.\nThe response shows the key as it was just before the deletion.\n\nIts action is `organization_api_keys.delete`. The organization owner can always\ncall this endpoint. Once the organization has enabled IAM, so can a user whose\nroles allow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleIamAPIKeysDelete,
	HideHelpCommand: true,
}

func handleIamAPIKeysList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamAPIKeyListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Iam.APIKeys.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "iam:api-keys list",
			Transform:      transform,
		})
	} else {
		iter := client.Iam.APIKeys.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "iam:api-keys list",
			Transform:      transform,
		})
	}
}

func handleIamAPIKeysDelete(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Iam.APIKeys.Delete(ctx, cmd.Value("id").(string), options...)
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
		Title:          "iam:api-keys delete",
		Transform:      transform,
	})
}
