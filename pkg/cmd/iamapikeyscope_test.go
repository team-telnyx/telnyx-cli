// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestIamAPIKeysScopesCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:api-keys:scopes", "create",
			"--id", "KEY019A6C2E5B7D4F1A8C3E9B0D2F4A6C8E",
			"--action", "phone_numbers.list",
			"--action", "number_order.create",
			"--action", "number.update",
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
			"effect: allow\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:api-keys:scopes", "create",
			"--id", "KEY019A6C2E5B7D4F1A8C3E9B0D2F4A6C8E",
		)
	})
}

func TestIamAPIKeysScopesUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:api-keys:scopes", "update",
			"--id", "KEY019A6C2E5B7D4F1A8C3E9B0D2F4A6C8E",
			"--scope-id", "5d2e8f14-6a37-4b9c-8e01-7f3a9c2d4b66",
			"--action", "phone_numbers.list",
			"--action", "number_order.*",
			"--effect", "allow",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"actions:\n" +
			"  - phone_numbers.list\n" +
			"  - number_order.*\n" +
			"effect: allow\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam:api-keys:scopes", "update",
			"--id", "KEY019A6C2E5B7D4F1A8C3E9B0D2F4A6C8E",
			"--scope-id", "5d2e8f14-6a37-4b9c-8e01-7f3a9c2d4b66",
		)
	})
}

func TestIamAPIKeysScopesList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:api-keys:scopes", "list",
			"--max-items", "10",
			"--id", "KEY019A6C2E5B7D4F1A8C3E9B0D2F4A6C8E",
			"--page-number", "1",
			"--page-size", "1",
		)
	})
}

func TestIamAPIKeysScopesDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:api-keys:scopes", "delete",
			"--id", "KEY019A6C2E5B7D4F1A8C3E9B0D2F4A6C8E",
			"--scope-id", "9e4a1c7b-2d58-4f63-a0b9-3c6e8d1f5a27",
		)
	})
}
