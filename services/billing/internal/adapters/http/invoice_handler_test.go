package http

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fabioroberto/nfzin/services/billing/internal/application"
	"github.com/fabioroberto/nfzin/services/billing/internal/domain"
)

type repositoryStub struct{ invoice domain.Invoice }

func (stub repositoryStub) Create(context.Context, string) (domain.Invoice, error) {
	return stub.invoice, nil
}

type idsStub struct{}

func (idsStub) New() string { return "invoice-id" }

type itemAdderStub struct{ invoice domain.Invoice }

func (stub itemAdderStub) AddItem(context.Context, string, domain.InvoiceItem) (domain.Invoice, error) {
	return stub.invoice, nil
}

type catalogStub struct{}

func (catalogStub) ByID(context.Context, string) (application.ProductSnapshot, error) {
	return application.ProductSnapshot{ID: "product-id", Code: "PROD-001", Description: "Product"}, nil
}

func TestInvoiceHandlerCreatesOpenInvoice(t *testing.T) {
	invoice, err := domain.NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}
	handler := newInvoiceHandler(invoice)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/invoices", nil)
	response := httptest.NewRecorder()

	handler.Create(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusCreated)
	}
}

func TestInvoiceHandlerAddsItem(t *testing.T) {
	invoice, err := domain.NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := invoice.AddItem(domain.InvoiceItem{ProductID: "product-id", ProductCode: "PROD-001", Description: "Product", Quantity: 2}); err != nil {
		t.Fatal(err)
	}
	handler := newInvoiceHandler(invoice)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/invoices/invoice-id/items", bytes.NewBufferString(`{"productId":"product-id","quantity":2}`))
	request.SetPathValue("id", "invoice-id")
	response := httptest.NewRecorder()

	handler.AddItem(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
}

func newInvoiceHandler(invoice domain.Invoice) InvoiceHandler {
	create := application.NewCreateInvoice(repositoryStub{invoice: invoice}, idsStub{})
	add := application.NewAddInvoiceItem(itemAdderStub{invoice: invoice}, catalogStub{})
	return NewInvoiceHandler(create, add)
}
