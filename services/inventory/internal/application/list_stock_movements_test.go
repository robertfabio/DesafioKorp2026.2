package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
)

type stockMovementReaderStub struct {
	records   []StockMovementRecord
	total     int64
	err       error
	productID string
	limit     int
	offset    int
	calls     int
}

func (stub *stockMovementReaderStub) ListByProductID(
	_ context.Context,
	productID string,
	limit, offset int,
) ([]StockMovementRecord, int64, error) {
	stub.calls++
	stub.productID = productID
	stub.limit = limit
	stub.offset = offset
	return stub.records, stub.total, stub.err
}

func TestListStockMovementsReturnsSignedLedgerPage(t *testing.T) {
	referenceID := "invoice-id"
	occurredAt := time.Date(2026, time.August, 18, 12, 30, 0, 0, time.UTC)
	repository := &stockMovementReaderStub{
		total: 2,
		records: []StockMovementRecord{
			{
				ID: "out-id", ProductID: "product-id", Type: domain.StockMovementTypeOutInvoice,
				Quantity: 2, BalanceAfter: 3, ReferenceID: &referenceID, OccurredAt: occurredAt,
			},
			{
				ID: "initial-id", ProductID: "product-id", Type: domain.StockMovementTypeInitial,
				Quantity: 5, BalanceAfter: 5, OccurredAt: occurredAt.Add(-time.Hour),
			},
		},
	}

	page, err := NewListStockMovements(repository).Execute(context.Background(), "product-id", 2, 20)

	if err != nil {
		t.Fatal(err)
	}
	if repository.productID != "product-id" || repository.limit != 20 || repository.offset != 20 {
		t.Fatalf("ListByProductID() = %q/%d/%d, want product-id/20/20", repository.productID, repository.limit, repository.offset)
	}
	if page.Total != 2 || page.Page != 2 || page.PageSize != 20 || len(page.Items) != 2 {
		t.Fatalf("page = %+v", page)
	}
	if page.Items[0].Direction != domain.StockMovementDirectionOut || page.Items[0].Delta != -2 {
		t.Fatalf("invoice movement = %+v, want OUT/-2", page.Items[0])
	}
	if page.Items[0].ReferenceID == nil || *page.Items[0].ReferenceID != referenceID {
		t.Fatalf("invoice reference = %v, want %q", page.Items[0].ReferenceID, referenceID)
	}
	if page.Items[1].Direction != domain.StockMovementDirectionIn || page.Items[1].Delta != 5 {
		t.Fatalf("initial movement = %+v, want IN/+5", page.Items[1])
	}
}

func TestListStockMovementsRejectsInvalidInputBeforeRepository(t *testing.T) {
	tests := []struct {
		name      string
		productID string
		page      int
		pageSize  int
		want      error
	}{
		{name: "missing product", productID: "", page: 1, pageSize: 20, want: ErrProductNotFound},
		{name: "zero page", productID: "product-id", page: 0, pageSize: 20, want: ErrInvalidPagination},
		{name: "unsafe page size", productID: "product-id", page: 1, pageSize: 101, want: ErrInvalidPagination},
		{name: "overflowing offset", productID: "product-id", page: int(^uint(0) >> 1), pageSize: 100, want: ErrInvalidPagination},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &stockMovementReaderStub{}
			_, err := NewListStockMovements(repository).Execute(context.Background(), test.productID, test.page, test.pageSize)
			if !errors.Is(err, test.want) {
				t.Fatalf("Execute() error = %v, want %v", err, test.want)
			}
			if repository.calls != 0 {
				t.Fatalf("ListByProductID() calls = %d, want 0", repository.calls)
			}
		})
	}
}

func TestListStockMovementsRejectsUnknownMovementType(t *testing.T) {
	repository := &stockMovementReaderStub{
		records: []StockMovementRecord{{Type: domain.StockMovementType("UNKNOWN"), Quantity: 1}},
		total:   1,
	}

	_, err := NewListStockMovements(repository).Execute(context.Background(), "product-id", 1, 20)

	if !errors.Is(err, domain.ErrUnknownStockMovementType) {
		t.Fatalf("Execute() error = %v, want %v", err, domain.ErrUnknownStockMovementType)
	}
}
