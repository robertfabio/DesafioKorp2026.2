package application

import (
	"context"
	"testing"

	"github.com/fabioroberto/nfzin/services/billing/internal/domain"
)

type invoiceCreatorStub struct {
	receivedID string
	invoice    domain.Invoice
	calls      int
}

func (stub *invoiceCreatorStub) Create(_ context.Context, id string) (domain.Invoice, error) {
	stub.calls++
	stub.receivedID = id
	return stub.invoice, nil
}

type idGeneratorStub struct{ value string }

func (stub idGeneratorStub) New() string { return stub.value }

func TestCreateInvoiceUsesGeneratedIdentity(t *testing.T) {
	invoice, err := domain.NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}
	repository := &invoiceCreatorStub{invoice: invoice}
	useCase := NewCreateInvoice(repository, idGeneratorStub{value: "invoice-id"})

	created, err := useCase.Execute(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	if repository.calls != 1 || repository.receivedID != "invoice-id" {
		t.Fatalf("Create() calls/id = %d/%q", repository.calls, repository.receivedID)
	}
	if created.Status() != domain.InvoiceStatusOpen || created.Number() != 1 {
		t.Fatalf("created invoice = status %s, number %d", created.Status(), created.Number())
	}
	if created.ProcessingStatus() != domain.InvoiceProcessingStatusIdle {
		t.Fatalf("ProcessingStatus() = %s, want %s", created.ProcessingStatus(), domain.InvoiceProcessingStatusIdle)
	}
}
