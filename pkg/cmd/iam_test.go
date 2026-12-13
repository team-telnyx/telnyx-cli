// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestIamExplain(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam", "explain",
			"--action", "number_order.create",
			"--auth-method", "oauth2",
			"--principal-id", "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
			"--principal-type", "service_account",
			"--ip", "ip",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"action: number_order.create\n" +
			"auth_method: oauth2\n" +
			"principal_id: e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2\n" +
			"principal_type: service_account\n" +
			"ip: ip\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam", "explain",
		)
	})
}

func TestIamRetrieveAccessLogs(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam", "retrieve-access-logs",
			"--end-time", "'2019-12-27T18:11:19.117Z'",
			"--filter-action", "string",
			"--filter-cred-id", "string",
			"--filter-decision-reason", "string",
			"--filter-decision", "allow",
			"--filter-request-id", "string",
			"--filter-role-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--filter-service-account-id", "string",
			"--filter-user-id", "string",
			"--page-after", "page[after]",
			"--page-size", "1",
			"--start-time", "'2019-12-27T18:11:19.117Z'",
		)
	})
}

func TestIamSimulate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam", "simulate",
			"--principal-id", "b1d7e2c4-9a3f-4e58-8c61-0f2a7d5e9b13",
			"--principal-type", "user",
			"--request", "{action: number_order.create, auth_method: oauth2, ip: ip}",
			"--request", "{action: number.delete, auth_method: oauth2, ip: ip}",
			"--with-role-id", "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(iamSimulate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam", "simulate",
			"--principal-id", "b1d7e2c4-9a3f-4e58-8c61-0f2a7d5e9b13",
			"--principal-type", "user",
			"--request.action", "number_order.create",
			"--request.auth-method", "oauth2",
			"--request.ip", "ip",
			"--request.action", "number.delete",
			"--request.auth-method", "oauth2",
			"--request.ip", "ip",
			"--with-role-id", "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"principal_id: b1d7e2c4-9a3f-4e58-8c61-0f2a7d5e9b13\n" +
			"principal_type: user\n" +
			"requests:\n" +
			"  - action: number_order.create\n" +
			"    auth_method: oauth2\n" +
			"    ip: ip\n" +
			"  - action: number.delete\n" +
			"    auth_method: oauth2\n" +
			"    ip: ip\n" +
			"with_role_ids:\n" +
			"  - 8c4a9715-0246-4c6f-9eca-390e13bd8af0\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"iam", "simulate",
		)
	})
}
