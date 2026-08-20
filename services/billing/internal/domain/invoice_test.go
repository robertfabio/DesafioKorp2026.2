package domain

import (
	"errors"
	"testing"
)

func TestNewInvoiceStartsOpenAndIdle(t *testing.T) {
	invoice, err := NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}

	if invoice.Status() != InvoiceStatusOpen {
		t.Fatalf("Status() = %s, want %s", invoice.Status(), InvoiceStatusOpen)
	}
	if invoice.ProcessingStatus() != InvoiceProcessingStatusIdle {
		t.Fatalf("ProcessingStatus() = %s, want %s", invoice.ProcessingStatus(), InvoiceProcessingStatusIdle)
	}
}

func TestInvoiceRequiresItemsToStartClosing(t *testing.T) {
	invoice, err := NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}

	if err := invoice.StartClosing(); !errors.Is(err, ErrInvoiceHasNoItems) {
		t.Fatalf("StartClosing() error = %v, want %v", err, ErrInvoiceHasNoItems)
	}
}

func TestInvoiceClosingLifecycle(t *testing.T) {
	invoice, err := NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}
	item := InvoiceItem{ProductID: "product-id", ProductCode: "PROD-001", Description: "Product", Quantity: 1}

	if err := invoice.AddItem(item); err != nil {
		t.Fatal(err)
	}
	if err := invoice.StartClosing(); err != nil {
		t.Fatal(err)
	}
	if invoice.Status() != InvoiceStatusOpen || invoice.ProcessingStatus() != InvoiceProcessingStatusProcessing {
		t.Fatalf("invoice state = %s/%s, want OPEN/PROCESSING", invoice.Status(), invoice.ProcessingStatus())
	}
	if err := invoice.CompleteClosing(); err != nil {
		t.Fatal(err)
	}
	if invoice.Status() != InvoiceStatusClosed || invoice.ProcessingStatus() != InvoiceProcessingStatusCompleted {
		t.Fatalf("invoice state = %s/%s, want CLOSED/COMPLETED", invoice.Status(), invoice.ProcessingStatus())
	}
	if err := invoice.AddItem(item); !errors.Is(err, ErrInvoiceNotOpen) {
		t.Fatalf("AddItem() error = %v, want %v", err, ErrInvoiceNotOpen)
	}
}

func TestInvoiceClosingCanBeRetriedWithoutUnlockingItems(t *testing.T) {
	invoice, err := NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}
	item := InvoiceItem{ProductID: "product-id", ProductCode: "PROD-001", Description: "Product", Quantity: 1}
	if err := invoice.AddItem(item); err != nil {
		t.Fatal(err)
	}

	if err := invoice.StartClosing(); err != nil {
		t.Fatal(err)
	}
	if err := invoice.StartClosing(); err != nil {
		t.Fatalf("retry while processing: %v", err)
	}
	if err := invoice.AddItem(InvoiceItem{ProductID: "another-product", ProductCode: "PROD-002", Description: "Another", Quantity: 1}); !errors.Is(err, ErrInvoiceItemsLocked) {
		t.Fatalf("AddItem() error = %v, want %v", err, ErrInvoiceItemsLocked)
	}
	if err := invoice.FailClosing(); err != nil {
		t.Fatal(err)
	}
	if invoice.ProcessingStatus() != InvoiceProcessingStatusFailed {
		t.Fatalf("ProcessingStatus() = %s, want %s", invoice.ProcessingStatus(), InvoiceProcessingStatusFailed)
	}
	if err := invoice.AddItem(InvoiceItem{ProductID: "another-product", ProductCode: "PROD-002", Description: "Another", Quantity: 1}); !errors.Is(err, ErrInvoiceItemsLocked) {
		t.Fatalf("AddItem() after failure error = %v, want %v", err, ErrInvoiceItemsLocked)
	}
	if err := invoice.StartClosing(); err != nil {
		t.Fatalf("retry after failure: %v", err)
	}
	if invoice.ProcessingStatus() != InvoiceProcessingStatusProcessing {
		t.Fatalf("ProcessingStatus() = %s, want %s", invoice.ProcessingStatus(), InvoiceProcessingStatusProcessing)
	}
}

func TestCompletedInvoiceTransitionsAreIdempotent(t *testing.T) {
	invoice, err := RestoreInvoice("invoice-id", 1, InvoiceStatusClosed, InvoiceProcessingStatusCompleted, []InvoiceItem{{
		ProductID: "product-id", ProductCode: "PROD-001", Description: "Product", Quantity: 1,
	}})
	if err != nil {
		t.Fatal(err)
	}

	if err := invoice.StartClosing(); err != nil {
		t.Fatalf("StartClosing() error = %v", err)
	}
	if err := invoice.CompleteClosing(); err != nil {
		t.Fatalf("CompleteClosing() error = %v", err)
	}
	if err := invoice.FailClosing(); err != nil {
		t.Fatalf("FailClosing() error = %v", err)
	}
	if invoice.Status() != InvoiceStatusClosed || invoice.ProcessingStatus() != InvoiceProcessingStatusCompleted {
		t.Fatalf("invoice state = %s/%s, want CLOSED/COMPLETED", invoice.Status(), invoice.ProcessingStatus())
	}
}

func TestNewInvoiceRejectsInvalidIdentity(t *testing.T) {
	if _, err := NewInvoice("", 1); !errors.Is(err, ErrInvalidInvoiceID) {
		t.Fatalf("NewInvoice() error = %v, want %v", err, ErrInvalidInvoiceID)
	}
	if _, err := NewInvoice("invoice-id", 0); !errors.Is(err, ErrInvalidInvoiceNumber) {
		t.Fatalf("NewInvoice() error = %v, want %v", err, ErrInvalidInvoiceNumber)
	}
}
