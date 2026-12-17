// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestPortingOrdersAdditionalDocumentsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"porting-orders:additional-documents", "create",
			"--id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--additional-document", "{document_id: 40bc547a-7f96-4cd5-926a-da4842671e88, document_type: invoice}",
			"--additional-document", "{document_id: c1a2b3d4-0000-4000-8000-000000000001, document_type: loa}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(portingOrdersAdditionalDocumentsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"porting-orders:additional-documents", "create",
			"--id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--additional-document.document-id", "40bc547a-7f96-4cd5-926a-da4842671e88",
			"--additional-document.document-type", "invoice",
			"--additional-document.document-id", "c1a2b3d4-0000-4000-8000-000000000001",
			"--additional-document.document-type", "loa",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"additional_documents:\n" +
			"  - document_id: 40bc547a-7f96-4cd5-926a-da4842671e88\n" +
			"    document_type: invoice\n" +
			"  - document_id: c1a2b3d4-0000-4000-8000-000000000001\n" +
			"    document_type: loa\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"porting-orders:additional-documents", "create",
			"--id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		)
	})
}

func TestPortingOrdersAdditionalDocumentsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"porting-orders:additional-documents", "list",
			"--max-items", "10",
			"--id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--filter", "{document_type: [loa]}",
			"--page-number", "0",
			"--page-size", "0",
			"--sort", "{value: created_at}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(portingOrdersAdditionalDocumentsList)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"porting-orders:additional-documents", "list",
			"--max-items", "10",
			"--id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--filter.document-type", "[loa]",
			"--page-number", "0",
			"--page-size", "0",
			"--sort.value", "created_at",
		)
	})
}

func TestPortingOrdersAdditionalDocumentsDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"porting-orders:additional-documents", "delete",
			"--id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--additional-document-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		)
	})
}
