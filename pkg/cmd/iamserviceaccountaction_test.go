// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestIamServiceAccountsActionsDisable(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts:actions", "disable",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
		)
	})
}

func TestIamServiceAccountsActionsEnable(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts:actions", "enable",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
		)
	})
}
