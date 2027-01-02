// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestIamSettingsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:settings", "list",
		)
	})
}

func TestIamSettingsPatchAll(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:settings", "patch-all",
			"--enabled=true",
			"--service-account-token-rules", "{max_lifetime_days: 1}",
			"--v2-api-key-rules", "{max_lifetime_days: 1, require_scope: true}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(iamSettingsPatchAll)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:settings", "patch-all",
			"--enabled=true",
			"--service-account-token-rules.max-lifetime-days", "1",
			"--v2-api-key-rules.max-lifetime-days", "1",
			"--v2-api-key-rules.require-scope=true",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"enabled: true\n" +
			"service_account_token_rules:\n" +
			"  max_lifetime_days: 1\n" +
			"v2_api_key_rules:\n" +
			"  max_lifetime_days: 1\n" +
			"  require_scope: true\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:settings", "patch-all",
		)
	})
}
