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

var iamGrantsCreate = cli.Command{
	Name:        "create",
	Usage:       "Grants a role to a user, a service account, or a Mission Control organization\ngroup of the organization. A principal can hold at most 10 roles, and the\norganization owner cannot hold grants. Groups and their active members sync from\nMission Control every five minutes, keeping their Mission Control UUIDs.",
	Description: "Grants a role to a user, a service account, or a Mission Control organization\ngroup of the organization. A principal can hold at most 10 roles, and the\norganization owner cannot hold grants. Groups and their active members sync from\nMission Control every five minutes, keeping their Mission Control UUIDs.\n\nIts action is `iam_grants.create`. The organization owner can always call this\nendpoint. Once the organization has enabled IAM, so can a user whose roles allow\nthe action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "principal-id",
			Usage:    "The ID of the user, service account, or Mission Control organization group (UUID from `GET /v2/organizations/groups`), in lower case as the API returns it.",
			Required: true,
			BodyPath: "principal_id",
		},
		&requestflag.Flag[string]{
			Name:     "principal-type",
			Usage:    "Whether the principal is a user, a service account, or a group.",
			Required: true,
			BodyPath: "principal_type",
		},
		&requestflag.Flag[string]{
			Name:     "role-id",
			Usage:    "The role to grant, one of the organization's roles.",
			Required: true,
			BodyPath: "role_id",
		},
	},
	Action:          handleIamGrantsCreate,
	HideHelpCommand: true,
}

var iamGrantsList = cli.Command{
	Name:        "list",
	Usage:       "Lists the organization's grants, newest first. Filter by role to see who holds\nit, or by principal to see the roles a user or a service account holds.",
	Description: "Lists the organization's grants, newest first. Filter by role to see who holds\nit, or by principal to see the roles a user or a service account holds.\n\nIts action is `iam_grants.read`. The organization owner can always call this\nendpoint. Once the organization has enabled IAM, so can a user whose roles allow\nthe action. Service account tokens get `403`.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "filter-principal-id",
			Usage:     "Keeps the grants to this user or service account.",
			QueryPath: "filter[principal_id]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-principal-type",
			Usage:     "Keep grants for this principal type: `user`, `service_account`, or `group`.",
			QueryPath: "filter[principal_type]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-role-id",
			Usage:     "Keeps the grants of this role.",
			QueryPath: "filter[role_id]",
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
	Action:          handleIamGrantsList,
	HideHelpCommand: true,
}

var iamGrantsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Revokes a grant, so the principal no longer holds the role. While IAM is\nenabled, a user or a service account left without grants is refused every\naction, apart from the seven actions a user signed in with a session or an OAuth\ntoken always keeps: `account_levels.read`, `in_app_notification.read`,\n`organization.read`, `self.read`, `self.update`, `whoami.read`, and\n`workspace.read`. A change applies to new requests within five seconds.",
	Description: "Revokes a grant, so the principal no longer holds the role. While IAM is\nenabled, a user or a service account left without grants is refused every\naction, apart from the seven actions a user signed in with a session or an OAuth\ntoken always keeps: `account_levels.read`, `in_app_notification.read`,\n`organization.read`, `self.read`, `self.update`, `whoami.read`, and\n`workspace.read`. A change applies to new requests within five seconds.\n\nIts action is `iam_grants.delete`. The organization owner can always call this\nendpoint. Once the organization has enabled IAM, so can a user whose roles allow\nthe action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleIamGrantsDelete,
	HideHelpCommand: true,
}

func handleIamGrantsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamGrantNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.Grants.New(ctx, params, options...)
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
		Title:          "iam:grants create",
		Transform:      transform,
	})
}

func handleIamGrantsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamGrantListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Iam.Grants.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "iam:grants list",
			Transform:      transform,
		})
	} else {
		iter := client.Iam.Grants.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "iam:grants list",
			Transform:      transform,
		})
	}
}

func handleIamGrantsDelete(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Iam.Grants.Delete(ctx, cmd.Value("id").(string), options...)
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
		Title:          "iam:grants delete",
		Transform:      transform,
	})
}
