package application

import (
	"context"
	"errors"
	"testing"
)

type invoiceFinderStub struct {
	invoice    InvoiceListItem
	err        error
	receivedID string
}

func (stub *invoiceFinderStub) ByID(_ context.Context, id string) (InvoiceListItem, error) {
	stub.receivedID = id
	return stub.invoice, stub.err
}

func TestGetInvoiceReturnsPersistedInvoice(t *testing.T) {
	repository := &invoiceFinderStub{invoice: InvoiceListItem{
		ID: "invoice-id", Number: 7, Status: "OPEN", ProcessingStatus: "FAILED",
	}}
	useCase := NewGetInvoice(repository)

	invoice, err := useCase.Execute(context.Background(), "invoice-id")

	if err != nil {
		t.Fatal(err)
	}
	if repository.receivedID != "invoice-id" || invoice.Number != 7 || invoice.ProcessingStatus != "FAILED" {
		t.Fatalf("invoice/repository = %+v/%q", invoice, repository.receivedID)
	}
}

func TestGetInvoicePreservesNotFound(t *testing.T) {
	repository := &invoiceFinderStub{err: ErrInvoiceNotFound}
	useCase := NewGetInvoice(repository)

	_, err := useCase.Execute(context.Background(), "missing")

	if !errors.Is(err, ErrInvoiceNotFound) {
		t.Fatalf("Execute() error = %v, want %v", err, ErrInvoiceNotFound)
	}
}
