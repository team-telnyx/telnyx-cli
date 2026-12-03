// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestIamGuardrailStatementsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:guardrail:statements", "create",
			"--action", "*",
			"--effect", "allow",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"actions:\n" +
			"  - '*'\n" +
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
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"actions:\n" +
			"  - number.delete\n" +
			"effect: deny\n")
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
