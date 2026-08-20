package application

import (
	"context"
	"errors"
	"testing"
)

type invoiceReaderStub struct {
	items  []InvoiceListItem
	total  int64
	limit  int
	offset int
	calls  int
}

func (stub *invoiceReaderStub) List(_ context.Context, limit, offset int) ([]InvoiceListItem, int64, error) {
	stub.calls++
	stub.limit = limit
	stub.offset = offset
	return stub.items, stub.total, nil
}

func TestListInvoicesReturnsRequestedPage(t *testing.T) {
	repository := &invoiceReaderStub{
		items: []InvoiceListItem{{ID: "invoice-id", Number: 1, Status: "OPEN", ProcessingStatus: "IDLE"}},
		total: 25,
	}
	useCase := NewListInvoices(repository)

	page, err := useCase.Execute(context.Background(), 2, 10)

	if err != nil {
		t.Fatal(err)
	}
	if repository.limit != 10 || repository.offset != 10 {
		t.Fatalf("List() pagination = %d/%d, want 10/10", repository.limit, repository.offset)
	}
	if page.Page != 2 || page.PageSize != 10 || page.Total != 25 || len(page.Items) != 1 {
		t.Fatalf("page = %+v", page)
	}
	if page.Items[0].ProcessingStatus != "IDLE" {
		t.Fatalf("ProcessingStatus = %q, want IDLE", page.Items[0].ProcessingStatus)
	}
}

func TestListInvoicesReturnsEmptyItemsAsArray(t *testing.T) {
	useCase := NewListInvoices(&invoiceReaderStub{})

	page, err := useCase.Execute(context.Background(), 1, 20)

	if err != nil {
		t.Fatal(err)
	}
	if page.Items == nil {
		t.Fatal("Items = nil, want empty slice")
	}
}

func TestListInvoicesRejectsInvalidPaginationBeforeRepository(t *testing.T) {
	testCases := []struct {
		name     string
		page     int
		pageSize int
	}{
		{name: "page below one", page: 0, pageSize: 20},
		{name: "page size below one", page: 1, pageSize: 0},
		{name: "page size above maximum", page: 1, pageSize: 101},
		{name: "offset overflow", page: int(^uint(0) >> 1), pageSize: 100},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			repository := &invoiceReaderStub{}
			useCase := NewListInvoices(repository)

			_, err := useCase.Execute(context.Background(), testCase.page, testCase.pageSize)

			if !errors.Is(err, ErrInvalidPagination) {
				t.Fatalf("Execute() error = %v, want %v", err, ErrInvalidPagination)
			}
			if repository.calls != 0 {
				t.Fatalf("List() calls = %d, want 0", repository.calls)
			}
		})
	}
}
