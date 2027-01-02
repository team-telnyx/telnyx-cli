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

var messagingProfilesAutorespConfigsCreate = cli.Command{
	Name:        "create",
	Usage:       "Creates an auto-response rule on the specified messaging profile. Matching\ninbound messages trigger the configured response.",
	Description: "Creates an auto-response rule on the specified messaging profile. Matching\ninbound messages trigger the configured response.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "profile-id",
			Required:  true,
			PathParam: "profile_id",
		},
		&requestflag.Flag[string]{
			Name:     "country-code",
			Usage:    "ISO 3166-1 alpha-2 code of the sender's country the rule applies to, or `*` for every country. A rule for the sender's country takes precedence over a `*` rule, keyword by keyword. A `*` rule must include its `op`'s default keyword, exactly as written: `STOP` for `stop`, `START` for `start`, `HELP` for `info`.",
			Required: true,
			BodyPath: "country_code",
		},
		&requestflag.Flag[[]string]{
			Name:     "keyword",
			Usage:    "Keywords that trigger this rule, 1 to 20 characters each. Matching ignores case and surrounding spaces, and a keyword can appear in only one rule per messaging profile and `country_code`. Reserved keywords can only be used with one `op`: `STOP`, `STOPALL`, `STOP ALL`, `END`, `CANCEL`, `UNSUBSCRIBE`, `QUIT`, `REVOKE`, `OPT OUT`, `OPTOUT` and `OPT-OUT` with `stop`; `START` and `UNSTOP` with `start`; `HELP` with `info`. A rule created before these limits may keep an existing keyword that breaks them when updated with the same `op`.",
			Required: true,
			BodyPath: "keywords",
		},
		&requestflag.Flag[string]{
			Name:     "op",
			Usage:    "What a matching inbound message does: `stop` opts the sender out (creates a block rule), `start` opts them back in (removes it), and `info` only sends `resp_text`.",
			Required: true,
			BodyPath: "op",
		},
		&requestflag.Flag[string]{
			Name:     "resp-text",
			Usage:    "Reply sent to the sender when the rule matches.",
			BodyPath: "resp_text",
		},
	},
	Action:          handleMessagingProfilesAutorespConfigsCreate,
	HideHelpCommand: true,
}

var messagingProfilesAutorespConfigsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the matching criteria and response content for the specified\nauto-response rule.",
	Description: "Returns the matching criteria and response content for the specified\nauto-response rule.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "profile-id",
			Required:  true,
			PathParam: "profile_id",
		},
		&requestflag.Flag[string]{
			Name:      "autoresp-cfg-id",
			Required:  true,
			PathParam: "autoresp_cfg_id",
		},
	},
	Action:          handleMessagingProfilesAutorespConfigsRetrieve,
	HideHelpCommand: true,
}

var messagingProfilesAutorespConfigsUpdate = cli.Command{
	Name:        "update",
	Usage:       "Replaces the configuration of the specified auto-response rule.",
	Description: "Replaces the configuration of the specified auto-response rule.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "profile-id",
			Required:  true,
			PathParam: "profile_id",
		},
		&requestflag.Flag[string]{
			Name:      "autoresp-cfg-id",
			Required:  true,
			PathParam: "autoresp_cfg_id",
		},
		&requestflag.Flag[string]{
			Name:     "country-code",
			Usage:    "ISO 3166-1 alpha-2 code of the sender's country the rule applies to, or `*` for every country. A rule for the sender's country takes precedence over a `*` rule, keyword by keyword. A `*` rule must include its `op`'s default keyword, exactly as written: `STOP` for `stop`, `START` for `start`, `HELP` for `info`.",
			Required: true,
			BodyPath: "country_code",
		},
		&requestflag.Flag[[]string]{
			Name:     "keyword",
			Usage:    "Keywords that trigger this rule, 1 to 20 characters each. Matching ignores case and surrounding spaces, and a keyword can appear in only one rule per messaging profile and `country_code`. Reserved keywords can only be used with one `op`: `STOP`, `STOPALL`, `STOP ALL`, `END`, `CANCEL`, `UNSUBSCRIBE`, `QUIT`, `REVOKE`, `OPT OUT`, `OPTOUT` and `OPT-OUT` with `stop`; `START` and `UNSTOP` with `start`; `HELP` with `info`. A rule created before these limits may keep an existing keyword that breaks them when updated with the same `op`.",
			Required: true,
			BodyPath: "keywords",
		},
		&requestflag.Flag[string]{
			Name:     "op",
			Usage:    "What a matching inbound message does: `stop` opts the sender out (creates a block rule), `start` opts them back in (removes it), and `info` only sends `resp_text`.",
			Required: true,
			BodyPath: "op",
		},
		&requestflag.Flag[string]{
			Name:     "resp-text",
			Usage:    "Reply sent to the sender when the rule matches.",
			BodyPath: "resp_text",
		},
	},
	Action:          handleMessagingProfilesAutorespConfigsUpdate,
	HideHelpCommand: true,
}

var messagingProfilesAutorespConfigsList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "Returns the auto-response rules configured for the specified messaging profile.",
	Description: "Returns the auto-response rules configured for the specified messaging profile.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "profile-id",
			Required:  true,
			PathParam: "profile_id",
		},
		&requestflag.Flag[string]{
			Name:      "country-code",
			Usage:     "Filter results by country code.",
			QueryPath: "country_code",
		},
		&requestflag.Flag[map[string]any]{
			Name:      "created-at",
			Usage:     "Consolidated created_at parameter (deepObject style). Originally: created_at[gte], created_at[lte]",
			QueryPath: "created_at",
		},
		&requestflag.Flag[map[string]any]{
			Name:      "updated-at",
			Usage:     "Consolidated updated_at parameter (deepObject style). Originally: updated_at[gte], updated_at[lte]",
			QueryPath: "updated_at",
		},
	},
	Action:          handleMessagingProfilesAutorespConfigsList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"created-at": {
		&requestflag.InnerFlag[string]{
			Name:       "created-at.gte",
			InnerField: "gte",
		},
		&requestflag.InnerFlag[string]{
			Name:       "created-at.lte",
			InnerField: "lte",
		},
	},
	"updated-at": {
		&requestflag.InnerFlag[string]{
			Name:       "updated-at.gte",
			InnerField: "gte",
		},
		&requestflag.InnerFlag[string]{
			Name:       "updated-at.lte",
			InnerField: "lte",
		},
	},
})

var messagingProfilesAutorespConfigsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Deletes the specified auto-response rule from the messaging profile.",
	Description: "Deletes the specified auto-response rule from the messaging profile.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "profile-id",
			Required:  true,
			PathParam: "profile_id",
		},
		&requestflag.Flag[string]{
			Name:      "autoresp-cfg-id",
			Required:  true,
			PathParam: "autoresp_cfg_id",
		},
	},
	Action:          handleMessagingProfilesAutorespConfigsDelete,
	HideHelpCommand: true,
}

func handleMessagingProfilesAutorespConfigsCreate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("profile-id") && len(unusedArgs) > 0 {
		cmd.Set("profile-id", unusedArgs[0])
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

	params := telnyx.MessagingProfileAutorespConfigNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingProfiles.AutorespConfigs.New(
		ctx,
		cmd.Value("profile-id").(string),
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
		Title:          "messaging-profiles:autoresp-configs create",
		Transform:      transform,
	})
}

func handleMessagingProfilesAutorespConfigsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("autoresp-cfg-id") && len(unusedArgs) > 0 {
		cmd.Set("autoresp-cfg-id", unusedArgs[0])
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

	params := telnyx.MessagingProfileAutorespConfigGetParams{
		ProfileID: cmd.Value("profile-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingProfiles.AutorespConfigs.Get(
		ctx,
		cmd.Value("autoresp-cfg-id").(string),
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
		Title:          "messaging-profiles:autoresp-configs retrieve",
		Transform:      transform,
	})
}

func handleMessagingProfilesAutorespConfigsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("autoresp-cfg-id") && len(unusedArgs) > 0 {
		cmd.Set("autoresp-cfg-id", unusedArgs[0])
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

	params := telnyx.MessagingProfileAutorespConfigUpdateParams{
		ProfileID: cmd.Value("profile-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingProfiles.AutorespConfigs.Update(
		ctx,
		cmd.Value("autoresp-cfg-id").(string),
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
		Title:          "messaging-profiles:autoresp-configs update",
		Transform:      transform,
	})
}

func handleMessagingProfilesAutorespConfigsList(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("profile-id") && len(unusedArgs) > 0 {
		cmd.Set("profile-id", unusedArgs[0])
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

	params := telnyx.MessagingProfileAutorespConfigListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingProfiles.AutorespConfigs.List(
		ctx,
		cmd.Value("profile-id").(string),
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
		Title:          "messaging-profiles:autoresp-configs list",
		Transform:      transform,
	})
}

func handleMessagingProfilesAutorespConfigsDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("autoresp-cfg-id") && len(unusedArgs) > 0 {
		cmd.Set("autoresp-cfg-id", unusedArgs[0])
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

	params := telnyx.MessagingProfileAutorespConfigDeleteParams{
		ProfileID: cmd.Value("profile-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.MessagingProfiles.AutorespConfigs.Delete(
		ctx,
		cmd.Value("autoresp-cfg-id").(string),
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
		Title:          "messaging-profiles:autoresp-configs delete",
		Transform:      transform,
	})
}
