// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestIamServiceAccountsTokensCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts:tokens", "create",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
			"--name", "release-pipeline",
			"--expires-at", "'2027-05-24T00:00:00Z'",
			"--tag", "ci",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"name: release-pipeline\n" +
			"expires_at: '2027-05-24T00:00:00Z'\n" +
			"tags:\n" +
			"  - ci\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:service-accounts:tokens", "create",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
		)
	})
}

func TestIamServiceAccountsTokensRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts:tokens", "retrieve",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
			"--token-id", "SAT01A1D0299A618C233DCFFB31B8490913",
		)
	})
}

func TestIamServiceAccountsTokensUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts:tokens", "update",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
			"--token-id", "SAT01A1D0299A618C233DCFFB31B8490913",
			"--name", "x",
			"--tag", "ci",
			"--tag", "numbers",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"name: x\n" +
			"tags:\n" +
			"  - ci\n" +
			"  - numbers\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:service-accounts:tokens", "update",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
			"--token-id", "SAT01A1D0299A618C233DCFFB31B8490913",
		)
	})
}

func TestIamServiceAccountsTokensList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts:tokens", "list",
			"--max-items", "10",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
			"--filter-name-contains", "filter[name][contains]",
			"--filter-status", "active",
			"--filter-tags-overlap", "string",
			"--filter-used=true",
			"--page-number", "1",
			"--page-size", "1",
		)
	})
}

func TestIamServiceAccountsTokensDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts:tokens", "delete",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
			"--token-id", "SAT01A1D0299A618C233DCFFB31B8490913",
		)
	})
}
