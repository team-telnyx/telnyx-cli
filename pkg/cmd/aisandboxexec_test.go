// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestAISandboxesExecsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes:execs", "create",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--command", "python",
			"--command", "evaluate.py",
			"--command", "--split",
			"--command", "test",
			"--env", "{LOG_LEVEL: info}",
			"--timeout", "3600",
			"--workdir", "/app",
			"--idempotency-key", "x",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"command:\n" +
			"  - python\n" +
			"  - evaluate.py\n" +
			"  - '--split'\n" +
			"  - test\n" +
			"env:\n" +
			"  LOG_LEVEL: info\n" +
			"timeout: 3600\n" +
			"workdir: /app\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"ai:sandboxes:execs", "create",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--idempotency-key", "x",
		)
	})
}

func TestAISandboxesExecsRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes:execs", "retrieve",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--exec-id", "exec-0192f1c9-3e2a-7b1d-8c4f-5a6b7c8d9e0f",
			"--wait", "0",
		)
	})
}

func TestAISandboxesExecsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes:execs", "list",
			"--max-items", "10",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--page-number", "1",
			"--page-size", "1",
			"--status", "starting",
		)
	})
}

func TestAISandboxesExecsKill(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes:execs", "kill",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--exec-id", "exec-0192f1c9-3e2a-7b1d-8c4f-5a6b7c8d9e0f",
			"--signal", "SIGTERM",
			"--idempotency-key", "x",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("signal: SIGTERM")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"ai:sandboxes:execs", "kill",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--exec-id", "exec-0192f1c9-3e2a-7b1d-8c4f-5a6b7c8d9e0f",
			"--idempotency-key", "x",
		)
	})
}
