package application

import (
	"context"
	"testing"
)

type invoiceReaderStub struct {
	items []InvoiceListItem
	limit int
}

func (stub *invoiceReaderStub) List(_ context.Context, limit int) ([]InvoiceListItem, error) {
	stub.limit = limit
	return stub.items, nil
}

func TestListInvoicesReturnsPersistedInvoices(t *testing.T) {
	repository := &invoiceReaderStub{items: []InvoiceListItem{{ID: "invoice-id", Number: 1, Status: "OPEN"}}}
	useCase := NewListInvoices(repository)

	items, err := useCase.Execute(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	if repository.limit != 100 || len(items) != 1 {
		t.Fatalf("limit/items = %d/%d", repository.limit, len(items))
	}
}
