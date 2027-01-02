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

var availablePhoneNumbersList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "Searches the Telnyx inventory for available phone numbers. Filters support\nnumber patterns, location, number type, features, reservability, and other\ninventory constraints; the response includes matching numbers and search\nmetadata.",
	Description: "Searches the Telnyx inventory for available phone numbers. Filters support\nnumber patterns, location, number type, features, reservability, and other\ninventory constraints; the response includes matching numbers and search\nmetadata.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Originally: filter[phone_number], filter[locality], filter[administrative_area], filter[country_code], filter[national_destination_code], filter[rate_center], filter[phone_number_type], filter[features], filter[limit], filter[best_effort], filter[quickship], filter[reservable], filter[exclude_held_numbers]",
			QueryPath: "filter",
		},
	},
	Action:          handleAvailablePhoneNumbersList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[string]{
			Name:       "filter.administrative-area",
			Usage:      "Find numbers in a particular US state or CA province.",
			InnerField: "administrative_area",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "filter.aged-numbers",
			Usage:      "When true, filters available warehouse inventory to numbers whose modified_on timestamp is at least 120 days old. Reserved or held numbers are not subject to this age condition; behavior for other inventory providers may differ.",
			InnerField: "aged_numbers",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "filter.best-effort",
			Usage:      "Filter to determine if best effort results should be included. Only available in USA/CANADA.",
			InnerField: "best_effort",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "filter.consecutive",
			Usage:      "Return consecutive blocks of available numbers. Determines the block size for consecutive number search.",
			InnerField: "consecutive",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.country-code",
			Usage:      "Filter phone numbers by country.",
			InnerField: "country_code",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "filter.exclude-held-numbers",
			Usage:      "Filter to exclude phone numbers that are currently on hold/reserved for your account.",
			InnerField: "exclude_held_numbers",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "filter.exclude-prev-owned-numbers",
			Usage:      "When true, excludes numbers previously owned by the account.",
			InnerField: "exclude_prev_owned_numbers",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "filter.features",
			Usage:      "Filter phone numbers with specific features.",
			InnerField: "features",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "filter.international-sms-capable",
			Usage:      "Filter to numbers that support international SMS.",
			InnerField: "international_sms_capable",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "filter.limit",
			Usage:      "Limits the number of results. Defaults to 50. Values above the normal limit of 500 are clamped; account-specific limits may differ.",
			InnerField: "limit",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.locality",
			Usage:      "Filter phone numbers by city.",
			InnerField: "locality",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "filter.national-destination-code",
			Usage:      "Filter by the national destination code (area code) of the number. Accepts a single value, a comma-separated list, or repeated parameters.",
			InnerField: "national_destination_code",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "filter.only-reserved-numbers",
			Usage:      "When true, returns only numbers currently reserved for the account.",
			InnerField: "only_reserved_numbers",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "filter.phone-number",
			Usage:      "Filter phone numbers by pattern matching.",
			InnerField: "phone_number",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.phone-number-type",
			Usage:      "Filter phone numbers by number type.",
			InnerField: "phone_number_type",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "filter.quickship",
			Usage:      "Filter to exclude phone numbers that need additional time after to purchase to activate. Only applicable for +1 toll_free numbers.",
			InnerField: "quickship",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.rate-center",
			Usage:      "Filter phone numbers by rate center. This filter is only applicable to USA and Canada numbers.",
			InnerField: "rate_center",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "filter.reservable",
			Usage:      "Filter to ensure only numbers that can be reserved are included in the results.",
			InnerField: "reservable",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "filter.telnyx-bundle",
			Usage:      "When true, filters for numbers eligible for a Telnyx bundle, not numbers already assigned to a bundle.",
			InnerField: "telnyx_bundle",
		},
	},
})

func handleAvailablePhoneNumbersList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AvailablePhoneNumberListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AvailablePhoneNumbers.List(ctx, params, options...)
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
		Title:          "available-phone-numbers list",
		Transform:      transform,
	})
}
