// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestAIConversationsQualityList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:conversations:quality", "list",
			"--max-items", "10",
			"--assistant-id", "assistant_id",
			"--assistant-version-id", "assistant_version_id",
			"--ended-at-gte", "'2019-12-27T18:11:19.117Z'",
			"--ended-at-lte", "'2019-12-27T18:11:19.117Z'",
			"--page-number", "1",
			"--page-size", "1",
		)
	})
}

func TestAIConversationsQualityGet(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:conversations:quality", "get",
			"--conversation-id", "1d3c7b9a-5e2f-4a61-8b0d-7c9e2f4a6b13",
		)
	})
}
