package domain

import (
	"errors"
	"testing"
)

func TestNewInvoiceStartsOpen(t *testing.T) {
	invoice, err := NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}

	if invoice.Status() != InvoiceStatusOpen {
		t.Fatalf("Status() = %s, want %s", invoice.Status(), InvoiceStatusOpen)
	}
}

func TestInvoiceRequiresItemsToClose(t *testing.T) {
	invoice, err := NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}

	if err := invoice.Close(); !errors.Is(err, ErrInvoiceHasNoItems) {
		t.Fatalf("Close() error = %v, want %v", err, ErrInvoiceHasNoItems)
	}
}

func TestClosedInvoiceCannotChange(t *testing.T) {
	invoice, err := NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}
	item := InvoiceItem{ProductID: "product-id", ProductCode: "PROD-001", Description: "Product", Quantity: 1}

	if err := invoice.AddItem(item); err != nil {
		t.Fatal(err)
	}
	if err := invoice.Close(); err != nil {
		t.Fatal(err)
	}
	if err := invoice.AddItem(item); !errors.Is(err, ErrInvoiceNotOpen) {
		t.Fatalf("AddItem() error = %v, want %v", err, ErrInvoiceNotOpen)
	}
	if err := invoice.Close(); !errors.Is(err, ErrInvoiceNotOpen) {
		t.Fatalf("Close() error = %v, want %v", err, ErrInvoiceNotOpen)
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
