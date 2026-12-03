// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestAISandboxesExecsStdinClose(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes:execs:stdin", "close",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--exec-id", "exec-0192f1c9-3e2a-7b1d-8c4f-5a6b7c8d9e0f",
			"--idempotency-key", "x",
		)
	})
}
