// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestIamActionsRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:actions", "retrieve",
			"--id", "number_order.create",
		)
	})
}

func TestIamActionsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"iam:actions", "list",
			"--max-items", "10",
			"--filter-path", "filter[path]",
			"--filter-path-contains", "filter[path][contains]",
			"--filter-product-id", "filter[product_id]",
			"--filter-search", "filter[search]",
			"--page-number", "1",
			"--page-size", "1",
		)
	})
}
