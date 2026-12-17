// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestIamServiceAccountsFederatedCredentialsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts:federated-credentials", "create",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
			"--params", "{owner: acme, repository: voice-ivr, ref: refs/heads/main}",
			"--type", "github",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(iamServiceAccountsFederatedCredentialsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts:federated-credentials", "create",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
			"--params.owner", "acme",
			"--params.repository", "voice-ivr",
			"--params.ref", "refs/heads/main",
			"--type", "github",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"params:\n" +
			"  owner: acme\n" +
			"  repository: voice-ivr\n" +
			"  ref: refs/heads/main\n" +
			"type: github\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:service-accounts:federated-credentials", "create",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
		)
	})
}

func TestIamServiceAccountsFederatedCredentialsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts:federated-credentials", "list",
			"--max-items", "10",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
			"--page-number", "1",
			"--page-size", "1",
		)
	})
}

func TestIamServiceAccountsFederatedCredentialsDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:service-accounts:federated-credentials", "delete",
			"--id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
			"--credential-id", "7c9e6679-7425-40de-944b-e07fc1f90ae7",
		)
	})
}
