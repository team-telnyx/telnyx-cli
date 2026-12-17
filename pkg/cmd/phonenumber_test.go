// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestPhoneNumbersRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"phone-numbers", "retrieve",
			"--id", "1293384261075731499",
		)
	})
}

func TestPhoneNumbersUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"phone-numbers", "update",
			"--phone-number-id", "1293384261075731499",
			"--billing-group-id", "dc8e4d67-33a0-4cbb-af74-7b58f05bd494",
			"--connection-id", "dc8e4d67-33a0-4cbb-af74-7b58f05bd494",
			"--customer-reference", "customer-reference",
			"--deletion-lock-enabled=true",
			"--external-pin", "1234",
			"--hd-voice-enabled=true",
			"--noise-suppression", "inbound",
			"--tag", "tag",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"billing_group_id: dc8e4d67-33a0-4cbb-af74-7b58f05bd494\n" +
			"connection_id: dc8e4d67-33a0-4cbb-af74-7b58f05bd494\n" +
			"customer_reference: customer-reference\n" +
			"deletion_lock_enabled: true\n" +
			"external_pin: '1234'\n" +
			"hd_voice_enabled: true\n" +
			"noise_suppression: inbound\n" +
			"tags:\n" +
			"  - tag\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"phone-numbers", "update",
			"--phone-number-id", "1293384261075731499",
		)
	})
}

func TestPhoneNumbersList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"phone-numbers", "list",
			"--max-items", "10",
			"--filter", "{all_numbers: 'true', billing_group_id: 62e4bf2e-c278-4282-b524-488d9c9c43b2, bundle_id: bundle_id, connection_id: '1521916448077776306', country_iso_alpha2: US, customer_reference: customer_reference, emergency_address_id: '9102160989215728032', emergency_status: {eq: active}, has_bundle: 'true', inbound.call_interception_enabled: 'true', inbound.interception_app_id: inbound.interception_app_id, inbound.interception_app_name: inbound.interception_app_name, mobile_voice_enabled: 'true', no_connection_or_forward_only: 'true', number_type: {eq: local}, outbound.call_interception_enabled: 'true', outbound.interception_app_id: outbound.interception_app_id, outbound.interception_app_name: outbound.interception_app_name, phone_number: phone_number, source: ported, status: active, tag: tag, toll_free: 'true', voice.connection_name: {contains: test, ends_with: test, eq: test, starts_with: test}, voice.usage_payment_method: channel, without_tags: 'true'}",
			"--handle-messaging-profile-error", "false",
			"--page-number", "0",
			"--page-size", "0",
			"--sort", "connection_name",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(phoneNumbersList)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"phone-numbers", "list",
			"--max-items", "10",
			"--filter.all-numbers", "true",
			"--filter.billing-group-id", "62e4bf2e-c278-4282-b524-488d9c9c43b2",
			"--filter.bundle-id", "bundle_id",
			"--filter.connection-id", "1521916448077776306",
			"--filter.country-iso-alpha2", "US",
			"--filter.customer-reference", "customer_reference",
			"--filter.emergency-address-id", "9102160989215728032",
			"--filter.emergency-status", "{eq: active}",
			"--filter.has-bundle", "true",
			"--filter.inbound-call-interception-enabled", "true",
			"--filter.inbound-interception-app-id", "inbound.interception_app_id",
			"--filter.inbound-interception-app-name", "inbound.interception_app_name",
			"--filter.mobile-voice-enabled", "true",
			"--filter.no-connection-or-forward-only", "true",
			"--filter.number-type", "{eq: local}",
			"--filter.outbound-call-interception-enabled", "true",
			"--filter.outbound-interception-app-id", "outbound.interception_app_id",
			"--filter.outbound-interception-app-name", "outbound.interception_app_name",
			"--filter.phone-number", "phone_number",
			"--filter.source", "ported",
			"--filter.status", "active",
			"--filter.tag", "tag",
			"--filter.toll-free", "true",
			"--filter.voice-connection-name", "{contains: test, ends_with: test, eq: test, starts_with: test}",
			"--filter.voice-usage-payment-method", "channel",
			"--filter.without-tags", "true",
			"--handle-messaging-profile-error", "false",
			"--page-number", "0",
			"--page-size", "0",
			"--sort", "connection_name",
		)
	})
}

func TestPhoneNumbersDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"phone-numbers", "delete",
			"--id", "1293384261075731499",
		)
	})
}

func TestPhoneNumbersSlimList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"phone-numbers", "slim-list",
			"--max-items", "10",
			"--filter", "{all_numbers: 'true', billing_group_id: 62e4bf2e-c278-4282-b524-488d9c9c43b2, bundle_id: bundle_id, connection_id: '1521916448077776306', country_iso_alpha2: US, customer_reference: customer_reference, emergency_address_id: '9102160989215728032', emergency_status: {eq: active}, has_bundle: 'true', inbound.call_interception_enabled: 'true', inbound.interception_app_id: inbound.interception_app_id, inbound.interception_app_name: inbound.interception_app_name, mobile_voice_enabled: 'true', no_connection_or_forward_only: 'true', number_type: {eq: local}, outbound.call_interception_enabled: 'true', outbound.interception_app_id: outbound.interception_app_id, outbound.interception_app_name: outbound.interception_app_name, phone_number: phone_number, source: ported, status: active, tag: tag, voice.connection_name: {contains: test, ends_with: test, eq: test, starts_with: test}, voice.usage_payment_method: channel, without_tags: without_tags}",
			"--include-connection=true",
			"--include-tags=true",
			"--page-number", "0",
			"--page-size", "0",
			"--sort", "connection_name",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(phoneNumbersSlimList)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"phone-numbers", "slim-list",
			"--max-items", "10",
			"--filter.all-numbers", "true",
			"--filter.billing-group-id", "62e4bf2e-c278-4282-b524-488d9c9c43b2",
			"--filter.bundle-id", "bundle_id",
			"--filter.connection-id", "1521916448077776306",
			"--filter.country-iso-alpha2", "US",
			"--filter.customer-reference", "customer_reference",
			"--filter.emergency-address-id", "9102160989215728032",
			"--filter.emergency-status", "{eq: active}",
			"--filter.has-bundle", "true",
			"--filter.inbound-call-interception-enabled", "true",
			"--filter.inbound-interception-app-id", "inbound.interception_app_id",
			"--filter.inbound-interception-app-name", "inbound.interception_app_name",
			"--filter.mobile-voice-enabled", "true",
			"--filter.no-connection-or-forward-only", "true",
			"--filter.number-type", "{eq: local}",
			"--filter.outbound-call-interception-enabled", "true",
			"--filter.outbound-interception-app-id", "outbound.interception_app_id",
			"--filter.outbound-interception-app-name", "outbound.interception_app_name",
			"--filter.phone-number", "phone_number",
			"--filter.source", "ported",
			"--filter.status", "active",
			"--filter.tag", "tag",
			"--filter.voice-connection-name", "{contains: test, ends_with: test, eq: test, starts_with: test}",
			"--filter.voice-usage-payment-method", "channel",
			"--filter.without-tags", "without_tags",
			"--include-connection=true",
			"--include-tags=true",
			"--page-number", "0",
			"--page-size", "0",
			"--sort", "connection_name",
		)
	})
}
