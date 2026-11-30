// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestIamAPIKeysList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:api-keys", "list",
			"--max-items", "10",
			"--filter-status", "active",
			"--filter-status-ne", "active",
			"--filter-user-id", "filter[user_id]",
			"--page-number", "1",
			"--page-size", "1",
		)
	})
}

func TestIamAPIKeysDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:api-keys", "delete",
			"--id", "KEY019A6C2E5B7D4F1A8C3E9B0D2F4A6C8E",
		)
	})
}
