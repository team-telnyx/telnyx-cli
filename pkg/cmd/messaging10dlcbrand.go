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

var messaging10dlcBrandCreate = cli.Command{
	Name:        "create",
	Usage:       "This endpoint is used to create a new brand. A brand is an entity created by The\nCampaign Registry (TCR) that represents an organization or a company. It is this\nentity that TCR created campaigns will be associated with. Each brand creation\nwill entail an upfront, non-refundable $4 expense.",
	Description: "This endpoint is used to create a new brand. A brand is an entity created by The\nCampaign Registry (TCR) that represents an organization or a company. It is this\nentity that TCR created campaigns will be associated with. Each brand creation\nwill entail an upfront, non-refundable $4 expense.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "city",
			Usage:    "City name",
			Required: true,
			BodyPath: "city",
		},
		&requestflag.Flag[string]{
			Name:     "country",
			Usage:    "ISO2 2 characters country code. Example: US - United States",
			Required: true,
			BodyPath: "country",
		},
		&requestflag.Flag[string]{
			Name:     "display-name",
			Usage:    "Display name, marketing name, or DBA name of the brand.",
			Required: true,
			BodyPath: "displayName",
		},
		&requestflag.Flag[string]{
			Name:     "email",
			Usage:    "Valid email address of brand support contact.",
			Required: true,
			BodyPath: "email",
		},
		&requestflag.Flag[string]{
			Name:     "entity-type",
			Usage:    "Entity type behind the brand. This is the form of business establishment.",
			Required: true,
			BodyPath: "entityType",
		},
		&requestflag.Flag[string]{
			Name:     "phone",
			Usage:    "Valid phone number in e.164 international format.",
			Required: true,
			BodyPath: "phone",
		},
		&requestflag.Flag[string]{
			Name:     "postal-code",
			Usage:    "Postal codes. Use 5 digit zipcode for United States",
			Required: true,
			BodyPath: "postalCode",
		},
		&requestflag.Flag[string]{
			Name:     "state",
			Usage:    "State. Must be 2 letters code for United States.",
			Required: true,
			BodyPath: "state",
		},
		&requestflag.Flag[string]{
			Name:     "street",
			Usage:    "Street number and name.",
			Required: true,
			BodyPath: "street",
		},
		&requestflag.Flag[string]{
			Name:     "vertical",
			Usage:    "Vertical or industry segment of the brand or campaign.",
			Required: true,
			BodyPath: "vertical",
		},
		&requestflag.Flag[string]{
			Name:     "business-contact-email",
			Usage:    "Business contact email.\n\nRequired if `entityType` is `PUBLIC_PROFIT`. Otherwise, it is recommended to either omit this field or set it to `null`.",
			BodyPath: "businessContactEmail",
		},
		&requestflag.Flag[string]{
			Name:     "company-name",
			Usage:    "(Required for Non-profit/private/public) Legal company name.",
			BodyPath: "companyName",
		},
		&requestflag.Flag[string]{
			Name:     "ein",
			Usage:    "(Required for Non-profit) Government assigned corporate tax ID. EIN is 9-digits in U.S.",
			BodyPath: "ein",
		},
		&requestflag.Flag[string]{
			Name:     "first-name",
			Usage:    "First name of business contact.",
			BodyPath: "firstName",
		},
		&requestflag.Flag[string]{
			Name:     "ip-address",
			Usage:    "IP address of the browser requesting to create brand identity.",
			BodyPath: "ipAddress",
		},
		&requestflag.Flag[bool]{
			Name:     "is-reseller",
			Default:  false,
			BodyPath: "isReseller",
		},
		&requestflag.Flag[string]{
			Name:     "last-name",
			Usage:    "Last name of business contact.",
			BodyPath: "lastName",
		},
		&requestflag.Flag[string]{
			Name:     "mobile-phone",
			Usage:    "Valid mobile phone number in e.164 international format.",
			BodyPath: "mobilePhone",
		},
		&requestflag.Flag[bool]{
			Name:     "mock",
			Usage:    "Mock brand for testing purposes. Defaults to false.",
			Default:  false,
			BodyPath: "mock",
		},
		&requestflag.Flag[string]{
			Name:     "stock-exchange",
			Usage:    "(Required for public company) stock exchange.",
			BodyPath: "stockExchange",
		},
		&requestflag.Flag[string]{
			Name:     "stock-symbol",
			Usage:    "(Required for public company) stock symbol.",
			BodyPath: "stockSymbol",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-failover-url",
			Usage:    "Webhook failover URL for brand status updates.",
			BodyPath: "webhookFailoverURL",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-url",
			Usage:    "Webhook URL for brand status updates.",
			BodyPath: "webhookURL",
		},
		&requestflag.Flag[string]{
			Name:     "website",
			Usage:    "Brand website HTTP(S) URL.",
			BodyPath: "website",
		},
	},
	Action:          handleMessaging10dlcBrandCreate,
	HideHelpCommand: true,
}

var messaging10dlcBrandRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the details of a 10DLC brand by its brandId, including the count of\ncampaigns associated with the brand.",
	Description: "Returns the details of a 10DLC brand by its brandId, including the count of\ncampaigns associated with the brand.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "brand-id",
			Required:  true,
			PathParam: "brandId",
		},
	},
	Action:          handleMessaging10dlcBrandRetrieve,
	HideHelpCommand: true,
}

var messaging10dlcBrandUpdate = cli.Command{
	Name:        "update",
	Usage:       "Update a brand's attributes by `brandId`.",
	Description: "Update a brand's attributes by `brandId`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "brand-id",
			Required:  true,
			PathParam: "brandId",
		},
		&requestflag.Flag[string]{
			Name:     "alt-business-id",
			Usage:    "Alternate business identifier such as DUNS, LEI, or GIIN",
			BodyPath: "altBusinessId",
		},
		&requestflag.Flag[string]{
			Name:     "alt-business-id-type",
			Usage:    "An enumeration.",
			BodyPath: "altBusinessIdType",
		},
		&requestflag.Flag[string]{
			Name:     "business-contact-email",
			Usage:    "Business contact email.\n\nRequired if `entityType` will be changed to `PUBLIC_PROFIT`. Otherwise, it is recommended to either omit this field or set it to `null`.",
			BodyPath: "businessContactEmail",
		},
		&requestflag.Flag[string]{
			Name:     "city",
			Usage:    "City name",
			BodyPath: "city",
		},
		&requestflag.Flag[string]{
			Name:     "company-name",
			Usage:    "(Required for Non-profit/private/public) Legal company name.",
			BodyPath: "companyName",
		},
		&requestflag.Flag[string]{
			Name:     "country",
			Usage:    "ISO2 2 characters country code. Example: US - United States",
			BodyPath: "country",
		},
		&requestflag.Flag[string]{
			Name:     "display-name",
			Usage:    "Display or marketing name of the brand.",
			BodyPath: "displayName",
		},
		&requestflag.Flag[string]{
			Name:     "ein",
			Usage:    "(Required for Non-profit) Government assigned corporate tax ID. EIN is 9-digits in U.S.",
			BodyPath: "ein",
		},
		&requestflag.Flag[string]{
			Name:     "email",
			Usage:    "Valid email address of brand support contact.",
			BodyPath: "email",
		},
		&requestflag.Flag[string]{
			Name:     "entity-type",
			Usage:    "Entity type behind the brand. This is the form of business establishment.",
			BodyPath: "entityType",
		},
		&requestflag.Flag[string]{
			Name:     "first-name",
			Usage:    "First name of business contact.",
			BodyPath: "firstName",
		},
		&requestflag.Flag[string]{
			Name:     "identity-status",
			Usage:    "The verification status of an active brand",
			BodyPath: "identityStatus",
		},
		&requestflag.Flag[string]{
			Name:     "ip-address",
			Usage:    "IP address of the browser requesting to create brand identity.",
			BodyPath: "ipAddress",
		},
		&requestflag.Flag[bool]{
			Name:     "is-reseller",
			BodyPath: "isReseller",
		},
		&requestflag.Flag[string]{
			Name:     "last-name",
			Usage:    "Last name of business contact.",
			BodyPath: "lastName",
		},
		&requestflag.Flag[string]{
			Name:     "phone",
			Usage:    "Valid phone number in e.164 international format.",
			BodyPath: "phone",
		},
		&requestflag.Flag[string]{
			Name:     "postal-code",
			Usage:    "Postal codes. Use 5 digit zipcode for United States",
			BodyPath: "postalCode",
		},
		&requestflag.Flag[string]{
			Name:     "state",
			Usage:    "State. Must be 2 letters code for United States.",
			BodyPath: "state",
		},
		&requestflag.Flag[string]{
			Name:     "stock-exchange",
			Usage:    "(Required for public company) stock exchange.",
			BodyPath: "stockExchange",
		},
		&requestflag.Flag[string]{
			Name:     "stock-symbol",
			Usage:    "(Required for public company) stock symbol.",
			BodyPath: "stockSymbol",
		},
		&requestflag.Flag[string]{
			Name:     "street",
			Usage:    "Street number and name.",
			BodyPath: "street",
		},
		&requestflag.Flag[string]{
			Name:     "vertical",
			Usage:    "Vertical or industry segment of the brand or campaign.",
			BodyPath: "vertical",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-failover-url",
			Usage:    "Webhook failover URL for brand status updates.",
			BodyPath: "webhookFailoverURL",
		},
		&requestflag.Flag[string]{
			Name:     "webhook-url",
			Usage:    "Webhook URL for brand status updates.",
			BodyPath: "webhookURL",
		},
		&requestflag.Flag[string]{
			Name:     "website",
			Usage:    "Brand website URL.",
			BodyPath: "website",
		},
	},
	Action:          handleMessaging10dlcBrandUpdate,
	HideHelpCommand: true,
}

var messaging10dlcBrandList = cli.Command{
	Name:        "list",
	Usage:       "This endpoint is used to list all brands associated with your organization.",
	Description: "This endpoint is used to list all brands associated with your organization.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "brand-id",
			Usage:     "Filter results by the Telnyx Brand id",
			QueryPath: "brandId",
		},
		&requestflag.Flag[string]{
			Name:      "country",
			Usage:     "Filter results by country.",
			QueryPath: "country",
		},
		&requestflag.Flag[string]{
			Name:      "display-name",
			Usage:     "Filter results by display name.",
			QueryPath: "displayName",
		},
		&requestflag.Flag[string]{
			Name:      "entity-type",
			Usage:     "Filter results by entity type.",
			QueryPath: "entityType",
		},
		&requestflag.Flag[int64]{
			Name:      "page",
			Usage:     "Page number to retrieve (1-based).",
			Default:   1,
			QueryPath: "page",
		},
		&requestflag.Flag[int64]{
			Name:      "records-per-page",
			Usage:     "number of records per page. maximum of 500",
			Default:   10,
			QueryPath: "recordsPerPage",
		},
		&requestflag.Flag[string]{
			Name:      "sort",
			Usage:     "Specifies the sort order for results. If not given, results are sorted by createdAt in descending order.",
			Default:   "-createdAt",
			QueryPath: "sort",
		},
		&requestflag.Flag[string]{
			Name:      "state",
			Usage:     "Filter results by state.",
			QueryPath: "state",
		},
		&requestflag.Flag[string]{
			Name:      "tcr-brand-id",
			Usage:     "Filter results by the TCR Brand id",
			QueryPath: "tcrBrandId",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleMessaging10dlcBrandList,
	HideHelpCommand: true,
}

var messaging10dlcBrandDelete = cli.Command{
	Name:        "delete",
	Usage:       "Delete Brand. This endpoint is used to delete a brand. Note the brand cannot be\ndeleted if it contains one or more active campaigns, the campaigns need to be\ninactive and at least 3 months old due to billing purposes.",
	Description: "Delete Brand. This endpoint is used to delete a brand. Note the brand cannot be\ndeleted if it contains one or more active campaigns, the campaigns need to be\ninactive and at least 3 months old due to billing purposes.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "brand-id",
			Required:  true,
			PathParam: "brandId",
		},
	},
	Action:          handleMessaging10dlcBrandDelete,
	HideHelpCommand: true,
}

var messaging10dlcBrandGetFeedback = cli.Command{
	Name:        "get-feedback",
	Usage:       "Get feedback about a brand by ID. This endpoint can be used after creating or\nrevetting a brand.",
	Description: "Get feedback about a brand by ID. This endpoint can be used after creating or\nrevetting a brand.\n\nPossible values for `.category[].id`:\n\n- `TAX_ID` - Data mismatch related to tax id and its associated properties.\n- `STOCK_SYMBOL` - Non public entity registered as a public for profit entity or\n  the stock information mismatch.\n- `GOVERNMENT_ENTITY` - Non government entity registered as a government entity.\n  Must be a U.S. government entity.\n- `NONPROFIT` - Not a recognized non-profit entity. No IRS tax-exempt status\n  found.\n- `OTHERS` - Details of the data misrepresentation if any.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "brand-id",
			Required:  true,
			PathParam: "brandId",
		},
	},
	Action:          handleMessaging10dlcBrandGetFeedback,
	HideHelpCommand: true,
}

var messaging10dlcBrandGetSMSOtpByReference = cli.Command{
	Name:        "get-sms-otp-by-reference",
	Usage:       "Query the status of an SMS OTP (One-Time Password) for Sole Proprietor brand\nverification.",
	Description: "Query the status of an SMS OTP (One-Time Password) for Sole Proprietor brand\nverification.\n\nThis endpoint allows you to check the delivery and verification status of an OTP\nsent during the Sole Proprietor brand verification process. You can query by\neither:\n\n- `referenceId` - The reference ID returned when the OTP was initially triggered\n- `brandId` - Query parameter for portal users to look up OTP status by Brand ID\n\nThe response includes delivery status, verification dates, and detailed delivery\ninformation.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "reference-id",
			Required:  true,
			PathParam: "referenceId",
		},
		&requestflag.Flag[string]{
			Name:      "brand-id",
			Usage:     "Filter by Brand ID for easier lookup in portal applications",
			QueryPath: "brandId",
		},
	},
	Action:          handleMessaging10dlcBrandGetSMSOtpByReference,
	HideHelpCommand: true,
}

var messaging10dlcBrandRetrieveSMSOtpStatus = cli.Command{
	Name:        "retrieve-sms-otp-status",
	Usage:       "Query the status of an SMS OTP (One-Time Password) for Sole Proprietor brand\nverification using the Brand ID.",
	Description: "Query the status of an SMS OTP (One-Time Password) for Sole Proprietor brand\nverification using the Brand ID.\n\nThis endpoint allows you to check the delivery and verification status of an OTP\nsent during the Sole Proprietor brand verification process by looking it up with\nthe brand ID.\n\nThe response includes delivery status, verification dates, and detailed delivery\ninformation.\n\n**Note:** This is an alternative to the `/10dlc/brand/smsOtp/{referenceId}`\nendpoint when you have the Brand ID but not the reference ID.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "brand-id",
			Required:  true,
			PathParam: "brandId",
		},
	},
	Action:          handleMessaging10dlcBrandRetrieveSMSOtpStatus,
	HideHelpCommand: true,
}

var messaging10dlcBrandRevet = cli.Command{
	Name:        "revet",
	Usage:       "This operation allows you to revet the brand. However, revetting is allowed once\nafter the successful brand registration and thereafter limited to once every 3\nmonths.",
	Description: "This operation allows you to revet the brand. However, revetting is allowed once\nafter the successful brand registration and thereafter limited to once every 3\nmonths.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "brand-id",
			Required:  true,
			PathParam: "brandId",
		},
	},
	Action:          handleMessaging10dlcBrandRevet,
	HideHelpCommand: true,
}

var messaging10dlcBrandTriggerSMSOtp = cli.Command{
	Name:        "trigger-sms-otp",
	Usage:       "Trigger or re-trigger an SMS OTP (One-Time Password) for Sole Proprietor brand\nverification.",
	Description: "Trigger or re-trigger an SMS OTP (One-Time Password) for Sole Proprietor brand\nverification.\n\n**Important Notes:**\n\n- Only allowed for Sole Proprietor (`SOLE_PROPRIETOR`) brands\n- Triggers generation of a one-time password sent to the `mobilePhone` number in\n  the brand's profile\n- Campaigns cannot be created until OTP verification is complete\n- US/CA numbers only for real OTPs; mock brands can use non-US/CA numbers for\n  testing\n- Returns a `referenceId` that can be used to check OTP status via the GET\n  `/10dlc/brand/smsOtp/{referenceId}` endpoint\n\n**Use Cases:**\n\n- Initial OTP trigger after Sole Proprietor brand creation\n- Re-triggering OTP if the user didn't receive or needs a new code",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "brand-id",
			Required:  true,
			PathParam: "brandId",
		},
		&requestflag.Flag[string]{
			Name:     "pin-sms",
			Usage:    "SMS message template to send the OTP. Must include `@OTP_PIN@` placeholder which will be replaced with the actual PIN",
			Required: true,
			BodyPath: "pinSms",
		},
		&requestflag.Flag[string]{
			Name:     "success-sms",
			Usage:    "SMS message to send upon successful OTP verification",
			Required: true,
			BodyPath: "successSms",
		},
	},
	Action:          handleMessaging10dlcBrandTriggerSMSOtp,
	HideHelpCommand: true,
}

var messaging10dlcBrandVerifySMSOtp = cli.Command{
	Name:        "verify-sms-otp",
	Usage:       "Verify the SMS OTP (One-Time Password) for Sole Proprietor brand verification.",
	Description: "Verify the SMS OTP (One-Time Password) for Sole Proprietor brand verification.\n\n**Verification Flow:**\n\n1. User receives OTP via SMS after triggering\n2. User submits the OTP pin through this endpoint\n3. Upon successful verification:\n   - A `BRAND_OTP_VERIFIED` webhook event is sent to the CSP\n   - The brand's `identityStatus` changes to `VERIFIED`\n   - Campaigns can now be created for this brand\n\n**Error Handling:**\n\nProvides proper error responses for:\n\n- Invalid OTP pins\n- Expired OTPs\n- OTP verification failures",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "brand-id",
			Required:  true,
			PathParam: "brandId",
		},
		&requestflag.Flag[string]{
			Name:     "otp-pin",
			Usage:    "The OTP PIN received via SMS",
			Required: true,
			BodyPath: "otpPin",
		},
	},
	Action:          handleMessaging10dlcBrandVerifySMSOtp,
	HideHelpCommand: true,
}

func handleMessaging10dlcBrandCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.Messaging10dlcBrandNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messaging10dlc.Brand.New(ctx, params, options...)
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
		Title:          "messaging-10dlc:brand create",
		Transform:      transform,
	})
}

func handleMessaging10dlcBrandRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("brand-id") && len(unusedArgs) > 0 {
		cmd.Set("brand-id", unusedArgs[0])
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
	_, err = client.Messaging10dlc.Brand.Get(ctx, cmd.Value("brand-id").(string), options...)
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
		Title:          "messaging-10dlc:brand retrieve",
		Transform:      transform,
	})
}

func handleMessaging10dlcBrandUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("brand-id") && len(unusedArgs) > 0 {
		cmd.Set("brand-id", unusedArgs[0])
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

	params := telnyx.Messaging10dlcBrandUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messaging10dlc.Brand.Update(
		ctx,
		cmd.Value("brand-id").(string),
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
		Title:          "messaging-10dlc:brand update",
		Transform:      transform,
	})
}

func handleMessaging10dlcBrandList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.Messaging10dlcBrandListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Messaging10dlc.Brand.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-10dlc:brand list",
			Transform:      transform,
		})
	} else {
		iter := client.Messaging10dlc.Brand.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "messaging-10dlc:brand list",
			Transform:      transform,
		})
	}
}

func handleMessaging10dlcBrandDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("brand-id") && len(unusedArgs) > 0 {
		cmd.Set("brand-id", unusedArgs[0])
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

	return client.Messaging10dlc.Brand.Delete(ctx, cmd.Value("brand-id").(string), options...)
}

func handleMessaging10dlcBrandGetFeedback(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("brand-id") && len(unusedArgs) > 0 {
		cmd.Set("brand-id", unusedArgs[0])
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
	_, err = client.Messaging10dlc.Brand.GetFeedback(ctx, cmd.Value("brand-id").(string), options...)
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
		Title:          "messaging-10dlc:brand get-feedback",
		Transform:      transform,
	})
}

func handleMessaging10dlcBrandGetSMSOtpByReference(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("reference-id") && len(unusedArgs) > 0 {
		cmd.Set("reference-id", unusedArgs[0])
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

	params := telnyx.Messaging10dlcBrandGetSMSOtpByReferenceParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messaging10dlc.Brand.GetSMSOtpByReference(
		ctx,
		cmd.Value("reference-id").(string),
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
		Title:          "messaging-10dlc:brand get-sms-otp-by-reference",
		Transform:      transform,
	})
}

func handleMessaging10dlcBrandRetrieveSMSOtpStatus(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("brand-id") && len(unusedArgs) > 0 {
		cmd.Set("brand-id", unusedArgs[0])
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
	_, err = client.Messaging10dlc.Brand.GetSMSOtpStatus(ctx, cmd.Value("brand-id").(string), options...)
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
		Title:          "messaging-10dlc:brand retrieve-sms-otp-status",
		Transform:      transform,
	})
}

func handleMessaging10dlcBrandRevet(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("brand-id") && len(unusedArgs) > 0 {
		cmd.Set("brand-id", unusedArgs[0])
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
	_, err = client.Messaging10dlc.Brand.Revet(ctx, cmd.Value("brand-id").(string), options...)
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
		Title:          "messaging-10dlc:brand revet",
		Transform:      transform,
	})
}

func handleMessaging10dlcBrandTriggerSMSOtp(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("brand-id") && len(unusedArgs) > 0 {
		cmd.Set("brand-id", unusedArgs[0])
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

	params := telnyx.Messaging10dlcBrandTriggerSMSOtpParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messaging10dlc.Brand.TriggerSMSOtp(
		ctx,
		cmd.Value("brand-id").(string),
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
		Title:          "messaging-10dlc:brand trigger-sms-otp",
		Transform:      transform,
	})
}

func handleMessaging10dlcBrandVerifySMSOtp(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("brand-id") && len(unusedArgs) > 0 {
		cmd.Set("brand-id", unusedArgs[0])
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

	params := telnyx.Messaging10dlcBrandVerifySMSOtpParams{}

	return client.Messaging10dlc.Brand.VerifySMSOtp(
		ctx,
		cmd.Value("brand-id").(string),
		params,
		options...,
	)
}
