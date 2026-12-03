// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestIamRolesStatementsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:roles:statements", "create",
			"--role-id", "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
			"--action", "phone_numbers.list",
			"--action", "number_order.create",
			"--action", "number.update",
			"--conditions", "{ip: [string]}",
			"--effect", "allow",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(iamRolesStatementsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:roles:statements", "create",
			"--role-id", "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
			"--action", "phone_numbers.list",
			"--action", "number_order.create",
			"--action", "number.update",
			"--conditions.ip", "[string]",
			"--effect", "allow",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"actions:\n" +
			"  - phone_numbers.list\n" +
			"  - number_order.create\n" +
			"  - number.update\n" +
			"conditions:\n" +
			"  ip:\n" +
			"    - string\n" +
			"effect: allow\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:roles:statements", "create",
			"--role-id", "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
		)
	})
}

func TestIamRolesStatementsUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:roles:statements", "update",
			"--role-id", "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
			"--statement-id", "f319340f-b0f0-4c3e-a0e5-d5f65bc1bc4a",
			"--action", "number.*",
			"--action", "number_order.*",
			"--action", "phone_numbers.list",
			"--effect", "allow",
			"--conditions", "{ip: [string]}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(iamRolesStatementsUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:roles:statements", "update",
			"--role-id", "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
			"--statement-id", "f319340f-b0f0-4c3e-a0e5-d5f65bc1bc4a",
			"--action", "number.*",
			"--action", "number_order.*",
			"--action", "phone_numbers.list",
			"--effect", "allow",
			"--conditions.ip", "[string]",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"actions:\n" +
			"  - number.*\n" +
			"  - number_order.*\n" +
			"  - phone_numbers.list\n" +
			"effect: allow\n" +
			"conditions:\n" +
			"  ip:\n" +
			"    - string\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:roles:statements", "update",
			"--role-id", "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
			"--statement-id", "f319340f-b0f0-4c3e-a0e5-d5f65bc1bc4a",
		)
	})
}

func TestIamRolesStatementsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:roles:statements", "list",
			"--max-items", "10",
			"--role-id", "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
			"--page-number", "1",
			"--page-size", "1",
		)
	})
}

func TestIamRolesStatementsDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:roles:statements", "delete",
			"--role-id", "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
			"--statement-id", "a52c8e71-3d94-4f0b-b6e2-9c17d4f8a023",
		)
	})
}
