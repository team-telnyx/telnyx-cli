// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestDNSServersCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"dns-servers", "create",
			"--name", "dns-ashburn",
			"--network-id", "0de011ae-ee53-4df4-ba96-754728eb5aad",
			"--region-code", "ashburn-va",
			"--forward-zone", "{forwarders: [10.60.0.53], zone: corp.internal}",
			"--forwarder", "10.60.0.53",
			"--zone", "corp.example",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(dnsServersCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"dns-servers", "create",
			"--name", "dns-ashburn",
			"--network-id", "0de011ae-ee53-4df4-ba96-754728eb5aad",
			"--region-code", "ashburn-va",
			"--forward-zone.forwarders", "[10.60.0.53]",
			"--forward-zone.zone", "corp.internal",
			"--forwarder", "10.60.0.53",
			"--zone", "corp.example",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"name: dns-ashburn\n" +
			"network_id: 0de011ae-ee53-4df4-ba96-754728eb5aad\n" +
			"region_code: ashburn-va\n" +
			"forward_zones:\n" +
			"  - forwarders:\n" +
			"      - 10.60.0.53\n" +
			"    zone: corp.internal\n" +
			"forwarders:\n" +
			"  - 10.60.0.53\n" +
			"zones:\n" +
			"  - corp.example\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"dns-servers", "create",
		)
	})
}

func TestDNSServersRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"dns-servers", "retrieve",
			"--id", "6a09cdc3-8948-47f0-aa62-74ac943d6c58",
		)
	})
}

func TestDNSServersUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"dns-servers", "update",
			"--id", "6a09cdc3-8948-47f0-aa62-74ac943d6c58",
			"--forward-zone", "{forwarders: [10.60.0.53], zone: corp.internal}",
			"--forwarder", "10.60.0.53",
			"--name", "dns-ashburn",
			"--zone", "corp.example",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(dnsServersUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"dns-servers", "update",
			"--id", "6a09cdc3-8948-47f0-aa62-74ac943d6c58",
			"--forward-zone.forwarders", "[10.60.0.53]",
			"--forward-zone.zone", "corp.internal",
			"--forwarder", "10.60.0.53",
			"--name", "dns-ashburn",
			"--zone", "corp.example",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"forward_zones:\n" +
			"  - forwarders:\n" +
			"      - 10.60.0.53\n" +
			"    zone: corp.internal\n" +
			"forwarders:\n" +
			"  - 10.60.0.53\n" +
			"name: dns-ashburn\n" +
			"zones:\n" +
			"  - corp.example\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"dns-servers", "update",
			"--id", "6a09cdc3-8948-47f0-aa62-74ac943d6c58",
		)
	})
}

func TestDNSServersList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"dns-servers", "list",
			"--max-items", "10",
			"--filter", "{network_id: 0de011ae-ee53-4df4-ba96-754728eb5aad}",
			"--page-number", "0",
			"--page-size", "0",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(dnsServersList)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"dns-servers", "list",
			"--max-items", "10",
			"--filter.network-id", "0de011ae-ee53-4df4-ba96-754728eb5aad",
			"--page-number", "0",
			"--page-size", "0",
		)
	})
}

func TestDNSServersDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"dns-servers", "delete",
			"--id", "6a09cdc3-8948-47f0-aa62-74ac943d6c58",
		)
	})
}
