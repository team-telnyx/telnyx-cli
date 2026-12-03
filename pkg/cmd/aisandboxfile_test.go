// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestAISandboxesFilesCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes:files", "create",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--path", "/",
			"--body", mocktest.TestFile(t, "Example data"),
			"--directory=true",
			"--idempotency-key", "x",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("Example data")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"ai:sandboxes:files", "create",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--path", "/",
			"--directory=true",
			"--idempotency-key", "x",
		)
	})
}

func TestAISandboxesFilesList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes:files", "list",
			"--max-items", "10",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--path", "/",
			"--list=true",
			"--page-number", "1",
			"--page-size", "1",
		)
	})
}

func TestAISandboxesFilesDeleteAll(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes:files", "delete-all",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--path", "/",
			"--recursive=true",
			"--idempotency-key", "x",
		)
	})
}
