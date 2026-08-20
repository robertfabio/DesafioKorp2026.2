package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/fabioroberto/nfzin/services/inventory/internal/application"
	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
	"github.com/fabioroberto/nfzin/services/inventory/internal/platform"
)

func TestStockMovementRepositoryListsPersistedLedger(t *testing.T) {
	pool := newInventoryIntegrationPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	ids := platform.UUIDGenerator{}
	productID := ids.New()
	invoiceID := ids.New()
	idempotencyKey := ids.New()
	registerStockTestCleanup(t, pool, productID, idempotencyKey)

	product, err := domain.NewProduct(productID, "history-"+productID, "Stock history integration test", 5)
	if err != nil {
		t.Fatal(err)
	}
	initialAt := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
	initialMovement := domain.NewInitialStockMovement(ids.New(), product, initialAt)
	if err := NewProductRepository(pool).Create(ctx, product, initialMovement); err != nil {
		t.Fatalf("create product: %v", err)
	}
	consume := application.NewConsumeStock(NewStockRepository(pool))
	if err := consume.Execute(ctx, newConsumeStockCommand(idempotencyKey, invoiceID, productID, 2)); err != nil {
		t.Fatalf("consume stock: %v", err)
	}

	records, total, err := NewStockMovementRepository(pool).ListByProductID(ctx, productID, 20, 0)

	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(records) != 2 {
		t.Fatalf("ledger = %d records/%d total, want 2/2", len(records), total)
	}
	if records[0].Type != domain.StockMovementTypeOutInvoice || records[0].Quantity != 2 || records[0].BalanceAfter != 3 {
		t.Fatalf("latest movement = %+v, want invoice consumption", records[0])
	}
	if records[0].ReferenceID == nil || *records[0].ReferenceID != invoiceID {
		t.Fatalf("latest movement reference = %v, want %q", records[0].ReferenceID, invoiceID)
	}
	if records[1].Type != domain.StockMovementTypeInitial || records[1].Quantity != 5 || records[1].BalanceAfter != 5 {
		t.Fatalf("oldest movement = %+v, want initial balance", records[1])
	}
	if records[1].ReferenceID != nil || !records[1].OccurredAt.Equal(initialAt) {
		t.Fatalf("initial movement metadata = %+v", records[1])
	}

	emptyPage, emptyPageTotal, err := NewStockMovementRepository(pool).ListByProductID(ctx, productID, 20, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(emptyPage) != 0 || emptyPageTotal != 2 {
		t.Fatalf("empty page = %d records/%d total, want 0/2", len(emptyPage), emptyPageTotal)
	}
}

func TestStockMovementRepositoryReturnsNotFoundForUnknownProduct(t *testing.T) {
	pool := newInventoryIntegrationPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, _, err := NewStockMovementRepository(pool).ListByProductID(ctx, platform.UUIDGenerator{}.New(), 20, 0)

	if !errors.Is(err, application.ErrProductNotFound) {
		t.Fatalf("ListByProductID() error = %v, want %v", err, application.ErrProductNotFound)
	}
}
