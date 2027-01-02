// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestIamGuardrailStatementsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:guardrail:statements", "create",
			"--action", "*",
			"--conditions", "{auth_methods: [v2_api_key]}",
			"--effect", "allow",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(iamGuardrailStatementsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:guardrail:statements", "create",
			"--action", "*",
			"--conditions.auth-methods", "[v2_api_key]",
			"--effect", "allow",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"actions:\n" +
			"  - '*'\n" +
			"conditions:\n" +
			"  auth_methods:\n" +
			"    - v2_api_key\n" +
			"effect: allow\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:guardrail:statements", "create",
		)
	})
}

func TestIamGuardrailStatementsUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:guardrail:statements", "update",
			"--statement-id", "b7e2d9f4-1a3c-4f6e-8d20-5c9a0e3f7b61",
			"--action", "number.delete",
			"--effect", "deny",
			"--conditions", "{auth_methods: [v2_api_key]}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(iamGuardrailStatementsUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:guardrail:statements", "update",
			"--statement-id", "b7e2d9f4-1a3c-4f6e-8d20-5c9a0e3f7b61",
			"--action", "number.delete",
			"--effect", "deny",
			"--conditions.auth-methods", "[v2_api_key]",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"actions:\n" +
			"  - number.delete\n" +
			"effect: deny\n" +
			"conditions:\n" +
			"  auth_methods:\n" +
			"    - v2_api_key\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:guardrail:statements", "update",
			"--statement-id", "b7e2d9f4-1a3c-4f6e-8d20-5c9a0e3f7b61",
		)
	})
}

func TestIamGuardrailStatementsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:guardrail:statements", "list",
			"--max-items", "10",
			"--page-number", "1",
			"--page-size", "1",
		)
	})
}

func TestIamGuardrailStatementsDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:guardrail:statements", "delete",
			"--statement-id", "b7e2d9f4-1a3c-4f6e-8d20-5c9a0e3f7b61",
		)
	})
}
