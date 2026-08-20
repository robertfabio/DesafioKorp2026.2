package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fabioroberto/nfzin/services/billing/internal/application"
	"github.com/fabioroberto/nfzin/services/billing/internal/domain"
)

const validInvoicePathID = "11111111-1111-4111-8111-111111111111"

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

type failingItemAdderStub struct{ err error }

func (stub failingItemAdderStub) AddItem(context.Context, string, domain.InvoiceItem) (domain.Invoice, error) {
	return domain.Invoice{}, stub.err
}

type catalogStub struct{}

func (catalogStub) ByID(context.Context, string) (application.ProductSnapshot, error) {
	return application.ProductSnapshot{ID: "product-id", Code: "PROD-001", Description: "Product"}, nil
}

type failingCatalogStub struct{ err error }

func (stub failingCatalogStub) ByID(context.Context, string) (application.ProductSnapshot, error) {
	return application.ProductSnapshot{}, stub.err
}

type catalogCallSpy struct{ calls int }

func (spy *catalogCallSpy) ByID(context.Context, string) (application.ProductSnapshot, error) {
	spy.calls++
	return application.ProductSnapshot{ID: "product-id", Code: "PROD-001", Description: "Product"}, nil
}

type closeRepositoryStub struct {
	started   domain.Invoice
	completed domain.Invoice
	startErr  error
}

func (stub closeRepositoryStub) StartClosing(context.Context, string) (domain.Invoice, error) {
	return stub.started, stub.startErr
}

func (stub closeRepositoryStub) CompleteClosing(context.Context, string) (domain.Invoice, error) {
	return stub.completed, nil
}

func (stub closeRepositoryStub) FailClosing(context.Context, string) error { return nil }

type closeStockConsumerStub struct{ err error }

func (stub closeStockConsumerStub) Consume(context.Context, application.StockConsumption) error {
	return stub.err
}

type closeRepositoryCallSpy struct{ calls int }

func (spy *closeRepositoryCallSpy) StartClosing(context.Context, string) (domain.Invoice, error) {
	spy.calls++
	return domain.Invoice{}, nil
}

func (*closeRepositoryCallSpy) CompleteClosing(context.Context, string) (domain.Invoice, error) {
	return domain.Invoice{}, nil
}

func (*closeRepositoryCallSpy) FailClosing(context.Context, string) error { return nil }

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
	var body map[string]any
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["processingStatus"] != "IDLE" {
		t.Fatalf("processingStatus = %v, want IDLE", body["processingStatus"])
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
	request.SetPathValue("id", validInvoicePathID)
	response := httptest.NewRecorder()

	handler.AddItem(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
}

func TestInvoiceHandlerRejectsTrailingJSONWhenAddingItem(t *testing.T) {
	invoice, err := domain.NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}
	handler := newInvoiceHandler(invoice)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/invoices/invoice-id/items", bytes.NewBufferString(`{"productId":"product-id","quantity":2} {}`))
	request.SetPathValue("id", validInvoicePathID)
	response := httptest.NewRecorder()

	handler.AddItem(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
	}
}

func TestInvoiceHandlerRejectsInvalidIdentifierBeforeCatalog(t *testing.T) {
	invoice, err := domain.NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}
	catalog := &catalogCallSpy{}
	handler := NewInvoiceHandler(
		application.NewCreateInvoice(repositoryStub{invoice: invoice}, idsStub{}),
		application.NewAddInvoiceItem(itemAdderStub{invoice: invoice}, catalog),
		application.NewCloseInvoice(closeRepositoryStub{started: invoice, completed: invoice}, closeStockConsumerStub{}),
	)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/invoices/not-a-uuid/items", bytes.NewBufferString(`{"productId":"product-id","quantity":2}`))
	request.SetPathValue("id", "not-a-uuid")
	response := httptest.NewRecorder()

	handler.AddItem(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
	}
	if catalog.calls != 0 {
		t.Fatalf("ByID() calls = %d, want 0", catalog.calls)
	}
	var problem struct {
		Type string `json:"type"`
	}
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatal(err)
	}
	if problem.Type != "INVALID_IDENTIFIER" {
		t.Fatalf("problem type = %q, want INVALID_IDENTIFIER", problem.Type)
	}
}

func TestInvoiceHandlerMapsAddItemProblems(t *testing.T) {
	invoice, err := domain.NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name       string
		add        application.AddInvoiceItem
		wantStatus int
		wantType   string
	}{
		{
			name:       "missing product",
			add:        application.NewAddInvoiceItem(itemAdderStub{invoice: invoice}, failingCatalogStub{err: application.ErrProductNotFound}),
			wantStatus: http.StatusNotFound,
			wantType:   "PRODUCT_NOT_FOUND",
		},
		{
			name:       "inventory unavailable",
			add:        application.NewAddInvoiceItem(itemAdderStub{invoice: invoice}, failingCatalogStub{err: application.ErrProductCatalogUnavailable}),
			wantStatus: http.StatusBadGateway,
			wantType:   "INVENTORY_UNAVAILABLE",
		},
		{
			name:       "billing persistence failure",
			add:        application.NewAddInvoiceItem(failingItemAdderStub{err: errors.New("database unavailable")}, catalogStub{}),
			wantStatus: http.StatusInternalServerError,
			wantType:   "INTERNAL_ERROR",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			create := application.NewCreateInvoice(repositoryStub{invoice: invoice}, idsStub{})
			closeInvoice := application.NewCloseInvoice(closeRepositoryStub{started: invoice, completed: invoice}, closeStockConsumerStub{})
			handler := NewInvoiceHandler(create, test.add, closeInvoice)
			request := httptest.NewRequest(http.MethodPost, "/api/v1/invoices/invoice-id/items", bytes.NewBufferString(`{"productId":"product-id","quantity":2}`))
			request.SetPathValue("id", validInvoicePathID)
			response := httptest.NewRecorder()

			handler.AddItem(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d: %s", response.Code, test.wantStatus, response.Body.String())
			}
			var problem struct {
				Type string `json:"type"`
			}
			if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
				t.Fatal(err)
			}
			if problem.Type != test.wantType {
				t.Fatalf("problem type = %q, want %q", problem.Type, test.wantType)
			}
		})
	}
}

func TestInvoiceHandlerClosesInvoice(t *testing.T) {
	processing, err := domain.RestoreInvoice("invoice-id", 1, domain.InvoiceStatusOpen, domain.InvoiceProcessingStatusProcessing, []domain.InvoiceItem{{
		ProductID: "product-id", ProductCode: "PROD-001", Description: "Product", Quantity: 2,
	}})
	if err != nil {
		t.Fatal(err)
	}
	completed, err := domain.RestoreInvoice("invoice-id", 1, domain.InvoiceStatusClosed, domain.InvoiceProcessingStatusCompleted, processing.Items())
	if err != nil {
		t.Fatal(err)
	}
	handler := newInvoiceHandlerWithClose(processing, closeRepositoryStub{started: processing, completed: completed}, closeStockConsumerStub{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/invoices/invoice-id/close", nil)
	request.SetPathValue("id", validInvoicePathID)
	response := httptest.NewRecorder()

	handler.Close(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	var body map[string]any
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "CLOSED" || body["processingStatus"] != "COMPLETED" {
		t.Fatalf("body = %+v", body)
	}
}

func TestInvoiceHandlerMapsCloseProblems(t *testing.T) {
	tests := []struct {
		name          string
		startErr      error
		consumeErr    error
		wantStatus    int
		wantType      string
		wantRetryable bool
	}{
		{name: "not found", startErr: application.ErrInvoiceNotFound, wantStatus: http.StatusNotFound, wantType: "INVOICE_NOT_FOUND"},
		{name: "empty invoice", startErr: domain.ErrInvoiceHasNoItems, wantStatus: http.StatusConflict, wantType: "INVOICE_HAS_NO_ITEMS"},
		{name: "insufficient stock", consumeErr: application.ErrInsufficientStock, wantStatus: http.StatusConflict, wantType: "INSUFFICIENT_STOCK", wantRetryable: false},
		{name: "consumption processing", consumeErr: application.ErrStockConsumptionInProcess, wantStatus: http.StatusConflict, wantType: "STOCK_CONSUMPTION_IN_PROCESS", wantRetryable: true},
		{name: "idempotency conflict", consumeErr: application.ErrStockConsumptionConflict, wantStatus: http.StatusConflict, wantType: "STOCK_CONSUMPTION_CONFLICT"},
		{name: "inventory unavailable", consumeErr: application.ErrInventoryUnavailable, wantStatus: http.StatusServiceUnavailable, wantType: "INVENTORY_UNAVAILABLE", wantRetryable: true},
	}
	processing, err := domain.RestoreInvoice("invoice-id", 1, domain.InvoiceStatusOpen, domain.InvoiceProcessingStatusProcessing, []domain.InvoiceItem{{
		ProductID: "product-id", ProductCode: "PROD-001", Description: "Product", Quantity: 2,
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := closeRepositoryStub{started: processing, completed: processing, startErr: test.startErr}
			handler := newInvoiceHandlerWithClose(processing, repository, closeStockConsumerStub{err: test.consumeErr})
			request := httptest.NewRequest(http.MethodPost, "/api/v1/invoices/invoice-id/close", nil)
			request.SetPathValue("id", validInvoicePathID)
			response := httptest.NewRecorder()

			handler.Close(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d: %s", response.Code, test.wantStatus, response.Body.String())
			}
			var problem struct {
				Type      string `json:"type"`
				Retryable bool   `json:"retryable"`
			}
			if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
				t.Fatal(err)
			}
			if problem.Type != test.wantType || problem.Retryable != test.wantRetryable {
				t.Fatalf("problem = %+v, want type/retryable %s/%t", problem, test.wantType, test.wantRetryable)
			}
		})
	}
}

func TestInvoiceHandlerMapsUnexpectedCloseFailure(t *testing.T) {
	invoice, err := domain.NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}
	handler := newInvoiceHandlerWithClose(invoice, closeRepositoryStub{startErr: errors.New("database unavailable")}, closeStockConsumerStub{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/invoices/invoice-id/close", nil)
	request.SetPathValue("id", validInvoicePathID)
	response := httptest.NewRecorder()

	handler.Close(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
}

func TestInvoiceHandlerRejectsInvalidCloseIdentifierBeforeRepository(t *testing.T) {
	invoice, err := domain.NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}
	repository := &closeRepositoryCallSpy{}
	handler := NewInvoiceHandler(
		application.NewCreateInvoice(repositoryStub{invoice: invoice}, idsStub{}),
		application.NewAddInvoiceItem(itemAdderStub{invoice: invoice}, catalogStub{}),
		application.NewCloseInvoice(repository, closeStockConsumerStub{}),
	)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/invoices/not-a-uuid/close", nil)
	request.SetPathValue("id", "not-a-uuid")
	response := httptest.NewRecorder()

	handler.Close(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
	}
	if repository.calls != 0 {
		t.Fatalf("StartClosing() calls = %d, want 0", repository.calls)
	}
}

func newInvoiceHandler(invoice domain.Invoice) InvoiceHandler {
	return newInvoiceHandlerWithClose(invoice, closeRepositoryStub{started: invoice, completed: invoice}, closeStockConsumerStub{})
}

func newInvoiceHandlerWithClose(invoice domain.Invoice, repository closeRepositoryStub, consumer closeStockConsumerStub) InvoiceHandler {
	create := application.NewCreateInvoice(repositoryStub{invoice: invoice}, idsStub{})
	add := application.NewAddInvoiceItem(itemAdderStub{invoice: invoice}, catalogStub{})
	closeInvoice := application.NewCloseInvoice(repository, consumer)
	return NewInvoiceHandler(create, add, closeInvoice)
}
