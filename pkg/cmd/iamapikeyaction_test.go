// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestIamAPIKeysActionsActivate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:api-keys:actions", "activate",
			"--id", "KEY019A4B1D3C6E8F0A2B4C6D8E0F1A3B5C",
		)
	})
}

func TestIamAPIKeysActionsDeactivate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:api-keys:actions", "deactivate",
			"--id", "KEY019A6C2E5B7D4F1A8C3E9B0D2F4A6C8E",
		)
	})
}
