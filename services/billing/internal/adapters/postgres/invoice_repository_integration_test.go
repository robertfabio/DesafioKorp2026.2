package postgres

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/fabioroberto/nfzin/services/billing/internal/application"
	"github.com/fabioroberto/nfzin/services/billing/internal/domain"
	"github.com/fabioroberto/nfzin/services/billing/internal/platform"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestInvoiceRepositoryClosingLifecycle(t *testing.T) {
	databaseURL := os.Getenv("BILLING_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("BILLING_TEST_DATABASE_URL is not configured")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	repository := NewInvoiceRepository(pool)
	invoiceID := platform.UUIDGenerator{}.New()
	invoice, err := repository.Create(ctx, invoiceID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM invoices WHERE id = $1`, invoiceID)
	})
	newerInvoiceID := platform.UUIDGenerator{}.New()
	if _, err := repository.Create(ctx, newerInvoiceID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM invoices WHERE id = $1`, newerInvoiceID)
	})
	if _, err := pool.Exec(ctx, `
		UPDATE invoices
		SET created_at = CASE id
			WHEN $1 THEN now() + interval '24 hours'
			WHEN $2 THEN now() + interval '48 hours'
		END
		WHERE id IN ($1, $2)`, invoiceID, newerInvoiceID); err != nil {
		t.Fatal(err)
	}

	firstPage, total, err := repository.List(ctx, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(firstPage) != 1 || firstPage[0].ID != newerInvoiceID {
		t.Fatalf("first page = %+v, want newest invoice %s", firstPage, newerInvoiceID)
	}
	if total < 2 {
		t.Fatalf("total = %d, want at least 2", total)
	}
	emptyPage, emptyPageTotal, err := repository.List(ctx, 1, int(total)+1)
	if err != nil {
		t.Fatal(err)
	}
	if len(emptyPage) != 0 || emptyPageTotal != total {
		t.Fatalf("empty page = %d items, total %d; want 0/%d", len(emptyPage), emptyPageTotal, total)
	}
	productID := platform.UUIDGenerator{}.New()
	invoice, err = repository.AddItem(ctx, invoiceID, domain.InvoiceItem{
		ProductID: productID, ProductCode: "TEST-001", Description: "Integration test", Quantity: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	persisted, err := repository.ByID(ctx, invoiceID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.ID != invoiceID || persisted.Number != invoice.Number() || len(persisted.Items) != 1 {
		t.Fatalf("persisted invoice = %+v", persisted)
	}
	_, err = repository.ByID(ctx, platform.UUIDGenerator{}.New())
	if !errors.Is(err, application.ErrInvoiceNotFound) {
		t.Fatalf("ByID() error = %v, want %v", err, application.ErrInvoiceNotFound)
	}

	invoice, err = repository.StartClosing(ctx, invoiceID)
	if err != nil {
		t.Fatal(err)
	}
	if invoice.ProcessingStatus() != domain.InvoiceProcessingStatusProcessing {
		t.Fatalf("ProcessingStatus() = %s", invoice.ProcessingStatus())
	}
	_, err = repository.AddItem(ctx, invoiceID, domain.InvoiceItem{
		ProductID: platform.UUIDGenerator{}.New(), ProductCode: "TEST-002", Description: "Locked", Quantity: 1,
	})
	if !errors.Is(err, domain.ErrInvoiceItemsLocked) {
		t.Fatalf("AddItem() error = %v, want %v", err, domain.ErrInvoiceItemsLocked)
	}
	if err := repository.FailClosing(ctx, invoiceID); err != nil {
		t.Fatal(err)
	}
	invoice, err = repository.StartClosing(ctx, invoiceID)
	if err != nil {
		t.Fatal(err)
	}
	if invoice.ProcessingStatus() != domain.InvoiceProcessingStatusProcessing || len(invoice.Items()) != 1 {
		t.Fatalf("retried invoice = %s with %d items", invoice.ProcessingStatus(), len(invoice.Items()))
	}
	invoice, err = repository.CompleteClosing(ctx, invoiceID)
	if err != nil {
		t.Fatal(err)
	}
	if invoice.Status() != domain.InvoiceStatusClosed || invoice.ProcessingStatus() != domain.InvoiceProcessingStatusCompleted {
		t.Fatalf("completed invoice = %s/%s", invoice.Status(), invoice.ProcessingStatus())
	}
	invoice, err = repository.StartClosing(ctx, invoiceID)
	if err != nil {
		t.Fatal(err)
	}
	if invoice.Status() != domain.InvoiceStatusClosed {
		t.Fatalf("idempotent result status = %s", invoice.Status())
	}
}
