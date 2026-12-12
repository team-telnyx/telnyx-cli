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

var dirReferencesCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Submit the two business references and one financial reference for a DIR.",
	Description: "Submit the two business references and one financial reference for a DIR.\n\nReferences (two business references and one financial reference) are needed only\nif the documents uploaded with the DIR don't already prove the business is\nlegitimate and financially stable. Any one of these is enough proof: audited or\ncertified financial statements (uploaded as `other`, with a description), a\ncommercial credit report (uploaded as `business_credit_report`), or references.\nTelnyx reviewers decide during vetting whether your documents are enough.\n\nReferences can't be changed while the DIR is `verified`. Update the DIR first,\nwhich returns it to draft.\n\nThe request body carries exactly two business references plus one financial\nreference. The first submission stores them and returns `201`. Resubmitting\nreturns `200`: identical values are simply confirmed and nothing is written,\nwhile changed values replace those references.\n\nA replaced reference's pending verification call is cancelled and its dial-in\ncode stops working, and the replacement contact is emailed fresh scheduling\ndetails. References whose details did not change keep their existing call, code,\nand the notice already sent to them.\n\nThe response always echoes the stored references in the same shape as the GET.\n\nWho qualifies: the two business references confirm the company's reputation and\noperations. Each should be a senior contact at an organization the business\nworks with, such as a vendor, partner, or client: a C-suite executive (CEO, CFO,\nCTO, COO), an owner or founder as reflected in the company's corporate records,\nor a senior manager, director, or executive. The financial reference confirms\nthe company pays its bills and should be a licensed certified public accountant\n(CPA) the company uses, a contact at a bank or financial institution that has a\nrelationship with the company, or a reasonable alternative banking or financial\nreference.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "dir-id",
			Required:  true,
			PathParam: "dir_id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "business-reference",
			Usage:    "Exactly two business references. Array order determines each one's slot: the first entry becomes slot 1 and the second becomes slot 2. Those slots are what you pass when updating a single reference later. Each should be a senior contact who can speak to your company's reputation and operations: a C-suite executive (CEO, CFO, CTO, COO), an owner or founder as reflected in your corporate records, or a senior manager, director, or executive at an organization you work with, such as a vendor, partner, or client.",
			Required: true,
			BodyPath: "business_references",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "financial-reference",
			Usage:    "One reference supplied at submit. The reference type is implied by the field that carries it (business_references vs financial_reference).",
			Required: true,
			BodyPath: "financial_reference",
		},
	},
	Action:          handleDirReferencesCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"business-reference": {
		&requestflag.InnerFlag[string]{
			Name:       "business-reference.email",
			Usage:      "Reference contact email address. Required: the reference is emailed scheduling and dial-in notices.",
			InnerField: "email",
		},
		&requestflag.InnerFlag[string]{
			Name:       "business-reference.full-name",
			Usage:      "Full name of the reference contact.",
			InnerField: "full_name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "business-reference.phone-e164",
			Usage:      "Reference phone number in E.164 format, e.g. +14155550123.",
			InnerField: "phone_e164",
		},
		&requestflag.InnerFlag[string]{
			Name:       "business-reference.timezone",
			Usage:      "IANA timezone id for the reference (e.g. America/New_York). Required: calls are only placed within the reference's local 8am-9pm window.",
			InnerField: "timezone",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "business-reference.job-title",
			Usage:      "Job title of the reference contact.",
			InnerField: "job_title",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "business-reference.organization",
			Usage:      "Organization the reference contact belongs to.",
			InnerField: "organization",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "business-reference.relationship-to-registrant",
			Usage:      "How the reference contact is related to the registering business.",
			InnerField: "relationship_to_registrant",
		},
	},
	"financial-reference": {
		&requestflag.InnerFlag[string]{
			Name:       "financial-reference.email",
			Usage:      "Reference contact email address. Required: the reference is emailed scheduling and dial-in notices.",
			InnerField: "email",
		},
		&requestflag.InnerFlag[string]{
			Name:       "financial-reference.full-name",
			Usage:      "Full name of the reference contact.",
			InnerField: "full_name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "financial-reference.phone-e164",
			Usage:      "Reference phone number in E.164 format, e.g. +14155550123.",
			InnerField: "phone_e164",
		},
		&requestflag.InnerFlag[string]{
			Name:       "financial-reference.timezone",
			Usage:      "IANA timezone id for the reference (e.g. America/New_York). Required: calls are only placed within the reference's local 8am-9pm window.",
			InnerField: "timezone",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "financial-reference.job-title",
			Usage:      "Job title of the reference contact.",
			InnerField: "job_title",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "financial-reference.organization",
			Usage:      "Organization the reference contact belongs to.",
			InnerField: "organization",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "financial-reference.relationship-to-registrant",
			Usage:      "How the reference contact is related to the registering business.",
			InnerField: "relationship_to_registrant",
		},
	},
})

var dirReferencesUpdate = cli.Command{
	Name:        "update",
	Usage:       "Partially update one reference, addressed by the DIR id plus the reference's\ntype (business or financial) and slot.",
	Description: "Partially update one reference, addressed by the DIR id plus the reference's\ntype (business or financial) and slot.\n\nCosmetic fields (full name, job title, organization, relationship, email) are\nalways editable. The phone number and timezone may only be changed while a\nscheduled call has not yet been dialed; if a call is in progress or all attempts\nare complete, those fields are locked. Changing the timezone reschedules any\npending call into the new local calling window.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "dir-id",
			Required:  true,
			PathParam: "dir_id",
		},
		&requestflag.Flag[string]{
			Name:      "ref-type",
			Usage:     `Allowed values: "business", "financial".`,
			Required:  true,
			PathParam: "ref_type",
		},
		&requestflag.Flag[int64]{
			Name:      "slot",
			Required:  true,
			PathParam: "slot",
		},
		&requestflag.Flag[string]{
			Name:     "email",
			Usage:    "The reference's email address. We email them scheduling and dial-in instructions before we call, so use an address they check.",
			BodyPath: "email",
		},
		&requestflag.Flag[string]{
			Name:     "full-name",
			Usage:    "The full name of the person we should contact as your reference.",
			BodyPath: "full_name",
		},
		&requestflag.Flag[*string]{
			Name:     "job-title",
			Usage:    "The reference contact's job title, for example CFO or Owner.",
			BodyPath: "job_title",
		},
		&requestflag.Flag[*string]{
			Name:     "organization",
			Usage:    "The name of the organization the reference contact works for.",
			BodyPath: "organization",
		},
		&requestflag.Flag[string]{
			Name:     "phone-e164",
			Usage:    "The reference's phone number in E.164 format, for example +14155550123. We call this number during their local business hours.",
			BodyPath: "phone_e164",
		},
		&requestflag.Flag[*string]{
			Name:     "relationship-to-registrant",
			Usage:    "How the reference contact is related to the registering business.",
			BodyPath: "relationship_to_registrant",
		},
		&requestflag.Flag[string]{
			Name:     "timezone",
			Usage:    "The reference's IANA time zone, for example America/New_York. We only call during their local 8am to 9pm hours, which is why we need it.",
			BodyPath: "timezone",
		},
	},
	Action:          handleDirReferencesUpdate,
	HideHelpCommand: true,
}

var dirReferencesList = cli.Command{
	Name:        "list",
	Usage:       "List the business and financial references submitted for a DIR.",
	Description: "List the business and financial references submitted for a DIR.\n\nReturns the two business references (slots 1 and 2) followed by the single\nfinancial reference. Each entry carries its `ref_type` and `slot`, which\ntogether address the reference when updating it, alongside the details supplied\nwhen it was submitted (name, title, organization, relationship, phone, email,\ntimezone). No internal identifiers are exposed. Returns an empty list when no\nreferences were submitted.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "dir-id",
			Required:  true,
			PathParam: "dir_id",
		},
	},
	Action:          handleDirReferencesList,
	HideHelpCommand: true,
}

func handleDirReferencesCreate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("dir-id") && len(unusedArgs) > 0 {
		cmd.Set("dir-id", unusedArgs[0])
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

	params := telnyx.DirReferenceNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Dir.References.New(
		ctx,
		cmd.Value("dir-id").(string),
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
		Title:          "dir:references create",
		Transform:      transform,
	})
}

func handleDirReferencesUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("slot") && len(unusedArgs) > 0 {
		cmd.Set("slot", unusedArgs[0])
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

	params := telnyx.DirReferenceUpdateParams{
		DirID:   cmd.Value("dir-id").(string),
		RefType: telnyx.DirReferenceUpdateParamsRefType(cmd.Value("ref-type").(string)),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Dir.References.Update(
		ctx,
		cmd.Value("slot").(int64),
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
		Title:          "dir:references update",
		Transform:      transform,
	})
}

func handleDirReferencesList(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("dir-id") && len(unusedArgs) > 0 {
		cmd.Set("dir-id", unusedArgs[0])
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
	_, err = client.Dir.References.List(ctx, cmd.Value("dir-id").(string), options...)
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
		Title:          "dir:references list",
		Transform:      transform,
	})
}
