// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestAvailablePhoneNumbersList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"available-phone-numbers", "list",
			"--filter", "{administrative_area: administrative_area, aged_numbers: true, best_effort: true, consecutive: 3, country_code: country_code, exclude_held_numbers: true, exclude_prev_owned_numbers: true, features: [sms], international_sms_capable: true, limit: 0, locality: locality, national_destination_code: [string], only_reserved_numbers: true, phone_number: {contains: contains, ends_with: ends_with, starts_with: starts_with}, phone_number_type: local, quickship: true, rate_center: rate_center, reservable: true, telnyx_bundle: true}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(availablePhoneNumbersList)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"available-phone-numbers", "list",
			"--filter.administrative-area", "administrative_area",
			"--filter.aged-numbers=true",
			"--filter.best-effort=true",
			"--filter.consecutive", "3",
			"--filter.country-code", "country_code",
			"--filter.exclude-held-numbers=true",
			"--filter.exclude-prev-owned-numbers=true",
			"--filter.features", "[sms]",
			"--filter.international-sms-capable=true",
			"--filter.limit", "0",
			"--filter.locality", "locality",
			"--filter.national-destination-code", "[string]",
			"--filter.only-reserved-numbers=true",
			"--filter.phone-number", "{contains: contains, ends_with: ends_with, starts_with: starts_with}",
			"--filter.phone-number-type", "local",
			"--filter.quickship=true",
			"--filter.rate-center", "rate_center",
			"--filter.reservable=true",
			"--filter.telnyx-bundle=true",
		)
	})
}
