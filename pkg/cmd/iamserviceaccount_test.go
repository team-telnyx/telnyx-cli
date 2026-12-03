// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestIamServiceAccountsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts", "create",
			"--name", "test-number-ci",
			"--description", "Orders test numbers from the release pipeline",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"name: test-number-ci\n" +
			"description: Orders test numbers from the release pipeline\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:service-accounts", "create",
		)
	})
}

func TestIamServiceAccountsRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts", "retrieve",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
		)
	})
}

func TestIamServiceAccountsUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts", "update",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
			"--description", "description",
			"--name", "release-ci",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"description: description\n" +
			"name: release-ci\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:service-accounts", "update",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
		)
	})
}

func TestIamServiceAccountsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts", "list",
			"--max-items", "10",
			"--filter-name-contains", "filter[name][contains]",
			"--filter-status", "active",
			"--page-number", "1",
			"--page-size", "1",
		)
	})
}

func TestIamServiceAccountsDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts", "delete",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
		)
	})
}
