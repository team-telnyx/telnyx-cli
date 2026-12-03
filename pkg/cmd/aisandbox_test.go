// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestAISandboxesCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes", "create",
			"--gpu", "{count: 8, type: B300}",
			"--image", "{ref: ghcr.io/acme/trainer:1.4}",
			"--block-network=true",
			"--cidr-allowlist", "[string]",
			"--command", "[python, train.py]",
			"--env", "{EPOCHS: '3'}",
			"--idle-timeout", "1",
			"--log-bucket", "36.9",
			"--name", "train-run-42",
			"--queue-timeout", "1800",
			"--readiness-probe", "{tcp_port: 1, exec: null}",
			"--tags", "{project: llm-ft}",
			"--timeout", "36000",
			"--workdir", "/app",
			"--idempotency-key", "x",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(aiSandboxesCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes", "create",
			"--gpu.count", "8",
			"--gpu.type", "B300",
			"--image.ref", "ghcr.io/acme/trainer:1.4",
			"--block-network=true",
			"--cidr-allowlist", "[string]",
			"--command", "[python, train.py]",
			"--env", "{EPOCHS: '3'}",
			"--idle-timeout", "1",
			"--log-bucket", "36.9",
			"--name", "train-run-42",
			"--queue-timeout", "1800",
			"--readiness-probe", "{tcp_port: 1, exec: null}",
			"--tags", "{project: llm-ft}",
			"--timeout", "36000",
			"--workdir", "/app",
			"--idempotency-key", "x",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"gpu:\n" +
			"  count: 8\n" +
			"  type: B300\n" +
			"image:\n" +
			"  ref: ghcr.io/acme/trainer:1.4\n" +
			"block_network: true\n" +
			"cidr_allowlist:\n" +
			"  - string\n" +
			"command:\n" +
			"  - python\n" +
			"  - train.py\n" +
			"env:\n" +
			"  EPOCHS: '3'\n" +
			"idle_timeout: 1\n" +
			"log_bucket: '36.9'\n" +
			"name: train-run-42\n" +
			"queue_timeout: 1800\n" +
			"readiness_probe:\n" +
			"  tcp_port: 1\n" +
			"  exec: null\n" +
			"tags:\n" +
			"  project: llm-ft\n" +
			"timeout: 36000\n" +
			"workdir: /app\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"ai:sandboxes", "create",
			"--idempotency-key", "x",
		)
	})
}

func TestAISandboxesRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes", "retrieve",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
		)
	})
}

func TestAISandboxesUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes", "update",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--tags", "{project: llm-ft, stage: eval}",
			"--idempotency-key", "x",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"tags:\n" +
			"  project: llm-ft\n" +
			"  stage: eval\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"ai:sandboxes", "update",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--idempotency-key", "x",
		)
	})
}

func TestAISandboxesList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes", "list",
			"--max-items", "10",
			"--name", "name",
			"--page-number", "1",
			"--page-size", "1",
			"--state", "queued",
			"--tag", "{foo: string}",
		)
	})
}

func TestAISandboxesRetrieveLogs(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes", "retrieve-logs",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--follow=true",
			"--page-after", "page[after]",
			"--page-size", "1",
			"--stream", "stdout",
			"--last-event-id", "Last-Event-ID",
		)
	})
}

func TestAISandboxesRetrieveMetrics(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes", "retrieve-metrics",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--from", "'2019-12-27T18:11:19.117Z'",
			"--to", "'2019-12-27T18:11:19.117Z'",
		)
	})
}

func TestAISandboxesRetrieveWait(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes", "retrieve-wait",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--timeout", "0",
		)
	})
}

func TestAISandboxesTerminate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:sandboxes", "terminate",
			"--sandbox-id", "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			"--idempotency-key", "x",
		)
	})
}
