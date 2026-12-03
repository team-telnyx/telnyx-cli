// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestIamRolesCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:roles", "create",
			"--name", "test-number-provisioner",
			"--description", "Searches, orders and assigns test numbers",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"name: test-number-provisioner\n" +
			"description: Searches, orders and assigns test numbers\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:roles", "create",
		)
	})
}

func TestIamRolesRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:roles", "retrieve",
			"--id", "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
		)
	})
}

func TestIamRolesUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:roles", "update",
			"--id", "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
			"--description", "Searches, orders, updates and assigns test numbers",
			"--name", "x",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"description: Searches, orders, updates and assigns test numbers\n" +
			"name: x\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:roles", "update",
			"--id", "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
		)
	})
}

func TestIamRolesList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:roles", "list",
			"--max-items", "10",
			"--page-number", "1",
			"--page-size", "1",
		)
	})
}

func TestIamRolesDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:roles", "delete",
			"--id", "2f9c4e71-6a05-4d38-9b1e-c4a7f2d8e530",
		)
	})
}
