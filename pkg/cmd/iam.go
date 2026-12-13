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

var iamExplain = cli.Command{
	Name:        "explain",
	Usage:       "Returns what IAM decides for one action and one user or service account of the\norganization, from the principal's current grants, with the roles behind the\ndecision. Nothing is changed.",
	Description: "Returns what IAM decides for one action and one user or service account of the\norganization, from the principal's current grants, with the roles behind the\ndecision. Nothing is changed.\n\nThe action is an exact action ID, and a wildcard or an unknown action answers\n`422`. Explain decides for the principal, not for a credential, so it does not\napply an API key's scope. While the organization has enabled IAM, explain\napplies the organization's guardrail, to the owner too. For a user other than\nthe owner and one of the seven actions a signed-in user always keeps, it answers\n`allow` whether or not IAM is enabled. Explain does not check that the principal\nexists, so an unknown ID is decided like a principal without grants.\n\nIts action is `iam.explain`. The organization owner can always call this\nendpoint. Once the organization has enabled IAM, so can a user whose roles allow\nthe action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "action",
			Usage:    "An exact action ID from the catalog. A wildcard is refused.",
			Required: true,
			BodyPath: "action",
		},
		&requestflag.Flag[string]{
			Name:     "auth-method",
			Usage:    "Authentication method of the hypothetical request. Actual API-key scopes are not evaluated.",
			Required: true,
			BodyPath: "auth_method",
		},
		&requestflag.Flag[string]{
			Name:     "principal-id",
			Usage:    "The ID of the user or service account to decide for.",
			Required: true,
			BodyPath: "principal_id",
		},
		&requestflag.Flag[string]{
			Name:     "principal-type",
			Usage:    "Whether the principal is a user or a service account.",
			Required: true,
			BodyPath: "principal_type",
		},
		&requestflag.Flag[*string]{
			Name:     "ip",
			Usage:    "The client IPv4 or IPv6 address to decide for, without a CIDR prefix. Without it, a matching statement with an IP condition counts as a deny.",
			BodyPath: "ip",
		},
	},
	Action:          handleIamExplain,
	HideHelpCommand: true,
}

var iamRetrieveAccessLogs = cli.Command{
	Name:        "retrieve-access-logs",
	Usage:       "Lists the organization's requests that IAM allowed or denied, oldest first, with\nthe action each needed, the decision, the reason, and the roles behind it.\nRequests IAM does not decide are not listed. The organization owner's requests\nappear only when IAM refuses them, and an organization that has not enabled IAM\nhas entries only for the seven actions a signed-in user always keeps, apart from\nrequests sent into it from a manager organization.",
	Description: "Lists the organization's requests that IAM allowed or denied, oldest first, with\nthe action each needed, the decision, the reason, and the roles behind it.\nRequests IAM does not decide are not listed. The organization owner's requests\nappear only when IAM refuses them, and an organization that has not enabled IAM\nhas entries only for the seven actions a signed-in user always keeps, apart from\nrequests sent into it from a manager organization.\n\nA request sent into a managed organization with `X-Managed-Account-Id` is\ndecided for its sender but listed in the managed organization's access logs,\nwith the managed organization's ID as `user_id`. For such a request, the\nsender's organization lists only a refused `managed_account.impersonate`.\n\nThe time range runs from `start_time` to `end_time` and spans at most 14 days.\n`end_time` defaults to now, and `start_time` to 14 days before `end_time`. Pages\nhold up to 500 entries, 249 by default. Pass `metadata.cursors.after` as\n`page[after]` to get the next page.\n\nIts action is `iam_access_logs.read`. The organization owner can always call\nthis endpoint. Once the organization has enabled IAM, so can a user whose roles\nallow the action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[any]{
			Name:      "end-time",
			Usage:     "The end of the time range, in ISO 8601. Defaults to now.",
			QueryPath: "end_time",
		},
		&requestflag.Flag[[]string]{
			Name:      "filter-action",
			Usage:     "Keeps the entries for these actions. One value, or several separated by commas.",
			QueryPath: "filter[action]",
		},
		&requestflag.Flag[[]string]{
			Name:      "filter-cred-id",
			Usage:     "Keeps the requests made with these credentials, such as an API key ID. One value, or several separated by commas.",
			QueryPath: "filter[cred_id]",
		},
		&requestflag.Flag[[]string]{
			Name:      "filter-decision-reason",
			Usage:     "Keeps the entries with these reasons. One value, or several separated by commas.",
			QueryPath: "filter[decision_reason]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-decision",
			Usage:     "Keeps the allowed or the refused requests.",
			QueryPath: "filter[decision]",
		},
		&requestflag.Flag[[]string]{
			Name:      "filter-request-id",
			Usage:     "Keeps the entries of these requests. One value, or several separated by commas.",
			QueryPath: "filter[request_id]",
		},
		&requestflag.Flag[[]string]{
			Name:      "filter-role-id",
			Usage:     "Keeps the entries where these roles allowed or denied the request. One value, or several separated by commas.",
			QueryPath: "filter[role_id]",
		},
		&requestflag.Flag[[]string]{
			Name:      "filter-service-account-id",
			Usage:     "Keeps the requests of these service accounts. One value, or several separated by commas.",
			QueryPath: "filter[service_account_id]",
		},
		&requestflag.Flag[[]string]{
			Name:      "filter-user-id",
			Usage:     "Keeps the requests of these users. One value, or several separated by commas.",
			QueryPath: "filter[user_id]",
		},
		&requestflag.Flag[string]{
			Name:      "page-after",
			Usage:     "The cursor of the next page, from `metadata.cursors.after`.",
			QueryPath: "page[after]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "The number of entries per page.",
			Default:   249,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[any]{
			Name:      "start-time",
			Usage:     "The start of the time range, in ISO 8601. Defaults to 14 days before `end_time`.",
			QueryPath: "start_time",
		},
	},
	Action:          handleIamRetrieveAccessLogs,
	HideHelpCommand: true,
}

var iamSimulate = requestflag.WithInnerFlags(cli.Command{
	Name:        "simulate",
	Usage:       "Decides a list of requests for a user or a service account as if it held exactly\nthe given roles instead of its current grants, whether or not the organization\nhas enabled IAM. Nothing is changed, so this is how a role is tested before it\nis granted. One decision comes back per request, in the same order.",
	Description: "Decides a list of requests for a user or a service account as if it held exactly\nthe given roles instead of its current grants, whether or not the organization\nhas enabled IAM. Nothing is changed, so this is how a role is tested before it\nis granted. One decision comes back per request, in the same order.\n\nA simulate names 1 to 10 roles of the organization and 1 to 50 requests, each an\nexact action ID. A role of another organization, a wildcard, or an unknown\naction answers `422`. Simulate decides from the given roles only, so it applies\nneither an API key's scope nor the actions a signed-in user always keeps. It\napplies the organization's guardrail whether or not IAM is enabled, to the owner\ntoo. The organization owner holds no roles, so the given roles do not change the\nowner's decisions.\n\nIts action is `iam.simulate`. The organization owner can always call this\nendpoint. Once the organization has enabled IAM, so can a user whose roles allow\nthe action. Service account tokens get `403`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "principal-id",
			Usage:    "The ID of the user or service account to decide for.",
			Required: true,
			BodyPath: "principal_id",
		},
		&requestflag.Flag[string]{
			Name:     "principal-type",
			Usage:    "Whether the principal is a user or a service account.",
			Required: true,
			BodyPath: "principal_type",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "request",
			Usage:    "The requests to decide.",
			Required: true,
			BodyPath: "requests",
		},
		&requestflag.Flag[[]string]{
			Name:     "with-role-id",
			Usage:    "The roles of the organization to decide with, in place of the principal's grants. Duplicates are removed.",
			Required: true,
			BodyPath: "with_role_ids",
		},
	},
	Action:          handleIamSimulate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"request": {
		&requestflag.InnerFlag[string]{
			Name:       "request.action",
			Usage:      "An exact action ID from the catalog. A wildcard is refused.",
			InnerField: "action",
		},
		&requestflag.InnerFlag[string]{
			Name:       "request.auth-method",
			Usage:      "Authentication method of the hypothetical request. Actual API-key scopes are not evaluated.",
			InnerField: "auth_method",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "request.ip",
			Usage:      "The client IPv4 or IPv6 address to decide for, without a CIDR prefix. Without it, a matching statement with an IP condition counts as a deny.",
			InnerField: "ip",
		},
	},
})

func handleIamExplain(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamExplainParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.Explain(ctx, params, options...)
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
		Title:          "iam explain",
		Transform:      transform,
	})
}

func handleIamRetrieveAccessLogs(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamGetAccessLogsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.GetAccessLogs(ctx, params, options...)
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
		Title:          "iam retrieve-access-logs",
		Transform:      transform,
	})
}

func handleIamSimulate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.IamSimulateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Iam.Simulate(ctx, params, options...)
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
		Title:          "iam simulate",
		Transform:      transform,
	})
}
