// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestSttIntegrationsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"stt-integrations", "create",
			"--model", "{name: v1, supported_languages: [en]}",
			"--name", "my-transcription-engine",
			"--websocket-url", "wss://stt.example.com/stream",
			"--connect-timeout-ms", "0",
			"--contact-email", "contact_email",
			"--data-retention-policy-url", "data_retention_policy_url",
			"--default-model", "v2",
			"--documentation-url", "https://stt.example.com/docs",
			"--fallback-engine", "fallback_engine",
			"--supported-encoding", "linear16",
			"--supported-encoding", "linear32",
			"--supported-sample-rate", "8000",
			"--supported-sample-rate", "16000",
			"--visibility", "private",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(sttIntegrationsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"stt-integrations", "create",
			"--model.name", "v1",
			"--model.supported-languages", "[en]",
			"--name", "my-transcription-engine",
			"--websocket-url", "wss://stt.example.com/stream",
			"--connect-timeout-ms", "0",
			"--contact-email", "contact_email",
			"--data-retention-policy-url", "data_retention_policy_url",
			"--default-model", "v2",
			"--documentation-url", "https://stt.example.com/docs",
			"--fallback-engine", "fallback_engine",
			"--supported-encoding", "linear16",
			"--supported-encoding", "linear32",
			"--supported-sample-rate", "8000",
			"--supported-sample-rate", "16000",
			"--visibility", "private",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"models:\n" +
			"  - name: v1\n" +
			"    supported_languages:\n" +
			"      - en\n" +
			"name: my-transcription-engine\n" +
			"websocket_url: wss://stt.example.com/stream\n" +
			"connect_timeout_ms: 0\n" +
			"contact_email: contact_email\n" +
			"data_retention_policy_url: data_retention_policy_url\n" +
			"default_model: v2\n" +
			"documentation_url: https://stt.example.com/docs\n" +
			"fallback_engine: fallback_engine\n" +
			"supported_encodings:\n" +
			"  - linear16\n" +
			"  - linear32\n" +
			"supported_sample_rates:\n" +
			"  - 8000\n" +
			"  - 16000\n" +
			"visibility: private\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"stt-integrations", "create",
		)
	})
}

func TestSttIntegrationsRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"stt-integrations", "retrieve",
			"--id", "id",
		)
	})
}

func TestSttIntegrationsUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"stt-integrations", "update",
			"--id", "id",
			"--connect-timeout-ms", "0",
			"--contact-email", "stt-oncall@example.com",
			"--data-retention-policy-url", "data_retention_policy_url",
			"--default-model", "v2",
			"--documentation-url", "https://example.com",
			"--fallback-engine", "fallback_engine",
			"--model", "{name: v1, supported_languages: [en]}",
			"--model", "{name: v2, supported_languages: [en, es]}",
			"--name", "name",
			"--visibility", "private",
			"--websocket-url", "wss://stt.example.com/stream",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(sttIntegrationsUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"stt-integrations", "update",
			"--id", "id",
			"--connect-timeout-ms", "0",
			"--contact-email", "stt-oncall@example.com",
			"--data-retention-policy-url", "data_retention_policy_url",
			"--default-model", "v2",
			"--documentation-url", "https://example.com",
			"--fallback-engine", "fallback_engine",
			"--model.name", "v1",
			"--model.supported-languages", "[en]",
			"--model.name", "v2",
			"--model.supported-languages", "[en, es]",
			"--name", "name",
			"--visibility", "private",
			"--websocket-url", "wss://stt.example.com/stream",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"connect_timeout_ms: 0\n" +
			"contact_email: stt-oncall@example.com\n" +
			"data_retention_policy_url: data_retention_policy_url\n" +
			"default_model: v2\n" +
			"documentation_url: https://example.com\n" +
			"fallback_engine: fallback_engine\n" +
			"models:\n" +
			"  - name: v1\n" +
			"    supported_languages:\n" +
			"      - en\n" +
			"  - name: v2\n" +
			"    supported_languages:\n" +
			"      - en\n" +
			"      - es\n" +
			"name: name\n" +
			"supported_encodings: []\n" +
			"supported_sample_rates: []\n" +
			"visibility: private\n" +
			"websocket_url: wss://stt.example.com/stream\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"stt-integrations", "update",
			"--id", "id",
		)
	})
}

func TestSttIntegrationsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"stt-integrations", "list",
			"--page", "{number: 1, size: 20}",
			"--status", "draft",
			"--visibility", "private",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(sttIntegrationsList)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"stt-integrations", "list",
			"--page.number", "1",
			"--page.size", "20",
			"--status", "draft",
			"--visibility", "private",
		)
	})
}

func TestSttIntegrationsDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"stt-integrations", "delete",
			"--id", "id",
		)
	})
}

func TestSttIntegrationsDisable(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"stt-integrations", "disable",
			"--id", "id",
		)
	})
}

func TestSttIntegrationsEnable(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"stt-integrations", "enable",
			"--id", "id",
		)
	})
}

func TestSttIntegrationsReplace(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"stt-integrations", "replace",
			"--id", "id",
			"--connect-timeout-ms", "0",
			"--contact-email", "stt-oncall@example.com",
			"--data-retention-policy-url", "data_retention_policy_url",
			"--default-model", "v2",
			"--documentation-url", "https://example.com",
			"--fallback-engine", "fallback_engine",
			"--model", "{name: v1, supported_languages: [en]}",
			"--model", "{name: v2, supported_languages: [en, es]}",
			"--name", "name",
			"--visibility", "private",
			"--websocket-url", "wss://stt.example.com/stream",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(sttIntegrationsReplace)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"stt-integrations", "replace",
			"--id", "id",
			"--connect-timeout-ms", "0",
			"--contact-email", "stt-oncall@example.com",
			"--data-retention-policy-url", "data_retention_policy_url",
			"--default-model", "v2",
			"--documentation-url", "https://example.com",
			"--fallback-engine", "fallback_engine",
			"--model.name", "v1",
			"--model.supported-languages", "[en]",
			"--model.name", "v2",
			"--model.supported-languages", "[en, es]",
			"--name", "name",
			"--visibility", "private",
			"--websocket-url", "wss://stt.example.com/stream",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"connect_timeout_ms: 0\n" +
			"contact_email: stt-oncall@example.com\n" +
			"data_retention_policy_url: data_retention_policy_url\n" +
			"default_model: v2\n" +
			"documentation_url: https://example.com\n" +
			"fallback_engine: fallback_engine\n" +
			"models:\n" +
			"  - name: v1\n" +
			"    supported_languages:\n" +
			"      - en\n" +
			"  - name: v2\n" +
			"    supported_languages:\n" +
			"      - en\n" +
			"      - es\n" +
			"name: name\n" +
			"supported_encodings: []\n" +
			"supported_sample_rates: []\n" +
			"visibility: private\n" +
			"websocket_url: wss://stt.example.com/stream\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"stt-integrations", "replace",
			"--id", "id",
		)
	})
}

func TestSttIntegrationsRetrieveDiscoverable(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"stt-integrations", "retrieve-discoverable",
			"--page", "{number: 1, size: 20}",
			"--status", "draft",
			"--visibility", "private",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(sttIntegrationsRetrieveDiscoverable)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"stt-integrations", "retrieve-discoverable",
			"--page.number", "1",
			"--page.size", "20",
			"--status", "draft",
			"--visibility", "private",
		)
	})
}
