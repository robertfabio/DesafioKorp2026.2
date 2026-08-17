package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fabioroberto/nfzin/services/billing/internal/application"
)

type invoiceQueryRepositoryStub struct{}

func (invoiceQueryRepositoryStub) List(context.Context, int) ([]application.InvoiceListItem, error) {
	return []application.InvoiceListItem{{ID: "invoice-id", Number: 1, Status: "OPEN", Items: []application.InvoiceItemListItem{}}}, nil
}

func TestInvoiceQueryHandlerListsInvoices(t *testing.T) {
	handler := NewInvoiceQueryHandler(application.NewListInvoices(invoiceQueryRepositoryStub{}))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	response := httptest.NewRecorder()

	handler.List(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
}
