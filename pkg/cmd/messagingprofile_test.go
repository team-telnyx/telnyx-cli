// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestMessagingProfilesCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"messaging-profiles", "create",
			"--name", "My name",
			"--whitelisted-destination", "US",
			"--ai-assistant-id", "ai_assistant-a80a9d4a-728c-4593-852c-2e93ad890000",
			"--alpha-sender", "sqF",
			"--daily-spend-limit", "269125115713",
			"--daily-spend-limit-enabled=true",
			"--enabled=true",
			"--features", "{ai_opt_out_detection_enabled: true, auto_chunk_long_messages: true}",
			"--health-webhook-url", "health_webhook_url",
			"--mm7-metadata", "{mm7_failover_webhook_url: https://backup.example.com/hooks, mm7_webhook_url: https://www.example.com/hooks}",
			"--mms-fall-back-to-sms=true",
			"--mms-transcoding=true",
			"--mobile-only=true",
			"--number-pool-settings", "{long_code_weight: 1, skip_unhealthy: true, toll_free_weight: 10, geomatch: false, sticky_sender: false}",
			"--redaction-enabled=true",
			"--redaction-level", "0",
			"--resource-group-id", "resource_group_id",
			"--smart-encoding=true",
			"--url-shortener-settings", "{domain: example.ex, prefix: '', prevent_additional_segments: true, replace_blacklist_only: true, send_webhooks: false}",
			"--webhook-api-version", "2",
			"--webhook-failover-url", "https://backup.example.com/hooks",
			"--webhook-url", "https://www.example.com/hooks",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(messagingProfilesCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"messaging-profiles", "create",
			"--name", "My name",
			"--whitelisted-destination", "US",
			"--ai-assistant-id", "ai_assistant-a80a9d4a-728c-4593-852c-2e93ad890000",
			"--alpha-sender", "sqF",
			"--daily-spend-limit", "269125115713",
			"--daily-spend-limit-enabled=true",
			"--enabled=true",
			"--features.ai-opt-out-detection-enabled=true",
			"--features.auto-chunk-long-messages=true",
			"--health-webhook-url", "health_webhook_url",
			"--mm7-metadata.mm7-failover-webhook-url", "https://backup.example.com/hooks",
			"--mm7-metadata.mm7-webhook-url", "https://www.example.com/hooks",
			"--mms-fall-back-to-sms=true",
			"--mms-transcoding=true",
			"--mobile-only=true",
			"--number-pool-settings.long-code-weight", "1",
			"--number-pool-settings.skip-unhealthy=true",
			"--number-pool-settings.toll-free-weight", "10",
			"--number-pool-settings.geomatch=false",
			"--number-pool-settings.sticky-sender=false",
			"--redaction-enabled=true",
			"--redaction-level", "0",
			"--resource-group-id", "resource_group_id",
			"--smart-encoding=true",
			"--url-shortener-settings.domain", "example.ex",
			"--url-shortener-settings.prefix", "",
			"--url-shortener-settings.prevent-additional-segments=true",
			"--url-shortener-settings.replace-blacklist-only=true",
			"--url-shortener-settings.send-webhooks=false",
			"--webhook-api-version", "2",
			"--webhook-failover-url", "https://backup.example.com/hooks",
			"--webhook-url", "https://www.example.com/hooks",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"name: My name\n" +
			"whitelisted_destinations:\n" +
			"  - US\n" +
			"ai_assistant_id: ai_assistant-a80a9d4a-728c-4593-852c-2e93ad890000\n" +
			"alpha_sender: sqF\n" +
			"daily_spend_limit: '269125115713'\n" +
			"daily_spend_limit_enabled: true\n" +
			"enabled: true\n" +
			"features:\n" +
			"  ai_opt_out_detection_enabled: true\n" +
			"  auto_chunk_long_messages: true\n" +
			"health_webhook_url: health_webhook_url\n" +
			"mm7_metadata:\n" +
			"  mm7_failover_webhook_url: https://backup.example.com/hooks\n" +
			"  mm7_webhook_url: https://www.example.com/hooks\n" +
			"mms_fall_back_to_sms: true\n" +
			"mms_transcoding: true\n" +
			"mobile_only: true\n" +
			"number_pool_settings:\n" +
			"  long_code_weight: 1\n" +
			"  skip_unhealthy: true\n" +
			"  toll_free_weight: 10\n" +
			"  geomatch: false\n" +
			"  sticky_sender: false\n" +
			"redaction_enabled: true\n" +
			"redaction_level: 0\n" +
			"resource_group_id: resource_group_id\n" +
			"smart_encoding: true\n" +
			"url_shortener_settings:\n" +
			"  domain: example.ex\n" +
			"  prefix: ''\n" +
			"  prevent_additional_segments: true\n" +
			"  replace_blacklist_only: true\n" +
			"  send_webhooks: false\n" +
			"webhook_api_version: '2'\n" +
			"webhook_failover_url: https://backup.example.com/hooks\n" +
			"webhook_url: https://www.example.com/hooks\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"messaging-profiles", "create",
		)
	})
}

func TestMessagingProfilesRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"messaging-profiles", "retrieve",
			"--messaging-profile-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		)
	})
}

func TestMessagingProfilesUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"messaging-profiles", "update",
			"--messaging-profile-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--ai-assistant-id", "ai_assistant-a80a9d4a-728c-4593-852c-2e93ad890000",
			"--alpha-sender", "sqF",
			"--daily-spend-limit", "269125115713",
			"--daily-spend-limit-enabled=true",
			"--enabled=true",
			"--features", "{ai_opt_out_detection_enabled: true, auto_chunk_long_messages: true}",
			"--mm7-metadata", "{mm7_failover_webhook_url: https://backup.example.com/hooks, mm7_webhook_url: https://www.example.com/hooks}",
			"--mms-fall-back-to-sms=true",
			"--mms-transcoding=true",
			"--mobile-only=true",
			"--name", "Updated Profile for Messages",
			"--number-pool-settings", "{long_code_weight: 2, skip_unhealthy: false, toll_free_weight: 10, geomatch: false, sticky_sender: true}",
			"--redaction-enabled=true",
			"--redaction-level", "0",
			"--smart-encoding=true",
			"--url-shortener-settings", "{domain: example.ex, prefix: cmpny, prevent_additional_segments: true, replace_blacklist_only: true, send_webhooks: false}",
			"--v1-secret", "rP1VamejkU2v0qIUxntqLW2c",
			"--webhook-api-version", "2",
			"--webhook-failover-url", "https://backup.example.com/hooks",
			"--webhook-url", "https://www.example.com/hooks",
			"--whitelisted-destination", "US",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(messagingProfilesUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"messaging-profiles", "update",
			"--messaging-profile-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--ai-assistant-id", "ai_assistant-a80a9d4a-728c-4593-852c-2e93ad890000",
			"--alpha-sender", "sqF",
			"--daily-spend-limit", "269125115713",
			"--daily-spend-limit-enabled=true",
			"--enabled=true",
			"--features.ai-opt-out-detection-enabled=true",
			"--features.auto-chunk-long-messages=true",
			"--mm7-metadata.mm7-failover-webhook-url", "https://backup.example.com/hooks",
			"--mm7-metadata.mm7-webhook-url", "https://www.example.com/hooks",
			"--mms-fall-back-to-sms=true",
			"--mms-transcoding=true",
			"--mobile-only=true",
			"--name", "Updated Profile for Messages",
			"--number-pool-settings.long-code-weight", "2",
			"--number-pool-settings.skip-unhealthy=false",
			"--number-pool-settings.toll-free-weight", "10",
			"--number-pool-settings.geomatch=false",
			"--number-pool-settings.sticky-sender=true",
			"--redaction-enabled=true",
			"--redaction-level", "0",
			"--smart-encoding=true",
			"--url-shortener-settings.domain", "example.ex",
			"--url-shortener-settings.prefix", "cmpny",
			"--url-shortener-settings.prevent-additional-segments=true",
			"--url-shortener-settings.replace-blacklist-only=true",
			"--url-shortener-settings.send-webhooks=false",
			"--v1-secret", "rP1VamejkU2v0qIUxntqLW2c",
			"--webhook-api-version", "2",
			"--webhook-failover-url", "https://backup.example.com/hooks",
			"--webhook-url", "https://www.example.com/hooks",
			"--whitelisted-destination", "US",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"ai_assistant_id: ai_assistant-a80a9d4a-728c-4593-852c-2e93ad890000\n" +
			"alpha_sender: sqF\n" +
			"daily_spend_limit: '269125115713'\n" +
			"daily_spend_limit_enabled: true\n" +
			"enabled: true\n" +
			"features:\n" +
			"  ai_opt_out_detection_enabled: true\n" +
			"  auto_chunk_long_messages: true\n" +
			"mm7_metadata:\n" +
			"  mm7_failover_webhook_url: https://backup.example.com/hooks\n" +
			"  mm7_webhook_url: https://www.example.com/hooks\n" +
			"mms_fall_back_to_sms: true\n" +
			"mms_transcoding: true\n" +
			"mobile_only: true\n" +
			"name: Updated Profile for Messages\n" +
			"number_pool_settings:\n" +
			"  long_code_weight: 2\n" +
			"  skip_unhealthy: false\n" +
			"  toll_free_weight: 10\n" +
			"  geomatch: false\n" +
			"  sticky_sender: true\n" +
			"redaction_enabled: true\n" +
			"redaction_level: 0\n" +
			"smart_encoding: true\n" +
			"url_shortener_settings:\n" +
			"  domain: example.ex\n" +
			"  prefix: cmpny\n" +
			"  prevent_additional_segments: true\n" +
			"  replace_blacklist_only: true\n" +
			"  send_webhooks: false\n" +
			"v1_secret: rP1VamejkU2v0qIUxntqLW2c\n" +
			"webhook_api_version: '2'\n" +
			"webhook_failover_url: https://backup.example.com/hooks\n" +
			"webhook_url: https://www.example.com/hooks\n" +
			"whitelisted_destinations:\n" +
			"  - US\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"messaging-profiles", "update",
			"--messaging-profile-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		)
	})
}

func TestMessagingProfilesList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"messaging-profiles", "list",
			"--max-items", "10",
			"--filter", "{name: name}",
			"--filter-name-contains", "filter[name][contains]",
			"--filter-name-eq", "filter[name][eq]",
			"--page-number", "0",
			"--page-size", "0",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(messagingProfilesList)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"messaging-profiles", "list",
			"--max-items", "10",
			"--filter.name", "name",
			"--filter-name-contains", "filter[name][contains]",
			"--filter-name-eq", "filter[name][eq]",
			"--page-number", "0",
			"--page-size", "0",
		)
	})
}

func TestMessagingProfilesDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"messaging-profiles", "delete",
			"--messaging-profile-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		)
	})
}

func TestMessagingProfilesListAlphanumericSenderIDs(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"messaging-profiles", "list-alphanumeric-sender-ids",
			"--max-items", "10",
			"--id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--page-number", "0",
			"--page-size", "0",
		)
	})
}

func TestMessagingProfilesListPhoneNumbers(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"messaging-profiles", "list-phone-numbers",
			"--max-items", "10",
			"--messaging-profile-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--page-number", "0",
			"--page-size", "0",
		)
	})
}

func TestMessagingProfilesListShortCodes(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"messaging-profiles", "list-short-codes",
			"--max-items", "10",
			"--messaging-profile-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--page-number", "0",
			"--page-size", "0",
		)
	})
}

func TestMessagingProfilesRetrieveMetrics(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"messaging-profiles", "retrieve-metrics",
			"--id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--time-frame", "1h",
		)
	})
}
