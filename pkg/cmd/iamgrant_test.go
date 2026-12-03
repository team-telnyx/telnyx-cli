// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestIamGrantsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:grants", "create",
			"--principal-id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
			"--principal-type", "service_account",
			"--role-id", "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"principal_id: e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2\n" +
			"principal_type: service_account\n" +
			"role_id: 8c4a9715-0246-4c6f-9eca-390e13bd8af0\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:grants", "create",
		)
	})
}

func TestIamGrantsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:grants", "list",
			"--max-items", "10",
			"--filter-principal-id", "filter[principal_id]",
			"--filter-principal-type", "user",
			"--filter-role-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--page-number", "1",
			"--page-size", "1",
		)
	})
}

func TestIamGrantsDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:grants", "delete",
			"--id", "c93f1a5e-7b24-4d86-9e0a-1f5b3c7d2e48",
		)
	})
}
