package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/fabioroberto/nfzin/services/billing/internal/application"
)

type invoiceQueryRepositoryStub struct {
	getError  error
	getCalls  int
	listCalls int
	limit     int
	offset    int
}

func (stub *invoiceQueryRepositoryStub) List(_ context.Context, limit, offset int) ([]application.InvoiceListItem, int64, error) {
	stub.listCalls++
	stub.limit = limit
	stub.offset = offset
	return []application.InvoiceListItem{{ID: "invoice-id", Number: 1, Status: "OPEN", ProcessingStatus: "FAILED", Items: []application.InvoiceItemListItem{}}}, 21, nil
}

func (stub *invoiceQueryRepositoryStub) ByID(context.Context, string) (application.InvoiceListItem, error) {
	stub.getCalls++
	if stub.getError != nil {
		return application.InvoiceListItem{}, stub.getError
	}
	return application.InvoiceListItem{ID: "invoice-id", Number: 1, Status: "OPEN", ProcessingStatus: "FAILED", Items: []application.InvoiceItemListItem{}}, nil
}

func TestInvoiceQueryHandlerListsInvoices(t *testing.T) {
	repository := &invoiceQueryRepositoryStub{}
	handler := NewInvoiceQueryHandler(application.NewListInvoices(repository), application.NewGetInvoice(repository))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	response := httptest.NewRecorder()

	handler.List(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if body := response.Body.String(); !strings.Contains(body, `"processingStatus":"FAILED"`) {
		t.Fatalf("body = %s, want processingStatus", body)
	}
	if body := response.Body.String(); !strings.Contains(body, `"page":1`) || !strings.Contains(body, `"pageSize":20`) || !strings.Contains(body, `"total":21`) {
		t.Fatalf("body = %s, want page metadata", body)
	}
	if repository.limit != 20 || repository.offset != 0 {
		t.Fatalf("List() pagination = %d/%d, want 20/0", repository.limit, repository.offset)
	}
}

func TestInvoiceQueryHandlerUsesRequestedPagination(t *testing.T) {
	repository := &invoiceQueryRepositoryStub{}
	handler := NewInvoiceQueryHandler(application.NewListInvoices(repository), application.NewGetInvoice(repository))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/invoices?page=2&pageSize=10", nil)
	response := httptest.NewRecorder()

	handler.List(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if repository.limit != 10 || repository.offset != 10 {
		t.Fatalf("List() pagination = %d/%d, want 10/10", repository.limit, repository.offset)
	}
}

func TestInvoiceQueryHandlerRejectsInvalidPaginationBeforeRepository(t *testing.T) {
	values := []string{
		"?page=invalid",
		"?page=0",
		"?pageSize=101",
		"?page=" + strconv.Itoa(int(^uint(0)>>1)) + "&pageSize=100",
	}

	for _, value := range values {
		t.Run(value, func(t *testing.T) {
			repository := &invoiceQueryRepositoryStub{}
			handler := NewInvoiceQueryHandler(application.NewListInvoices(repository), application.NewGetInvoice(repository))
			request := httptest.NewRequest(http.MethodGet, "/api/v1/invoices"+value, nil)
			response := httptest.NewRecorder()

			handler.List(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
			}
			if repository.listCalls != 0 {
				t.Fatalf("List() calls = %d, want 0", repository.listCalls)
			}
			if body := response.Body.String(); !strings.Contains(body, `"type":"INVALID_PAGINATION"`) {
				t.Fatalf("body = %s, want INVALID_PAGINATION", body)
			}
		})
	}
}

func TestInvoiceQueryHandlerGetsInvoice(t *testing.T) {
	repository := &invoiceQueryRepositoryStub{}
	handler := NewInvoiceQueryHandler(application.NewListInvoices(repository), application.NewGetInvoice(repository))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/invoices/11111111-1111-4111-8111-111111111111", nil)
	request.SetPathValue("id", "11111111-1111-4111-8111-111111111111")
	response := httptest.NewRecorder()

	handler.Get(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if body := response.Body.String(); !strings.Contains(body, `"id":"invoice-id"`) {
		t.Fatalf("body = %s, want invoice", body)
	}
}

func TestInvoiceQueryHandlerMapsMissingInvoice(t *testing.T) {
	repository := &invoiceQueryRepositoryStub{getError: application.ErrInvoiceNotFound}
	handler := NewInvoiceQueryHandler(application.NewListInvoices(repository), application.NewGetInvoice(repository))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/invoices/11111111-1111-4111-8111-111111111111", nil)
	request.SetPathValue("id", "11111111-1111-4111-8111-111111111111")
	response := httptest.NewRecorder()

	handler.Get(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
	if body := response.Body.String(); !strings.Contains(body, `"type":"INVOICE_NOT_FOUND"`) {
		t.Fatalf("body = %s, want problem type", body)
	}
}

func TestInvoiceQueryHandlerRejectsInvalidIdentifierBeforeRepository(t *testing.T) {
	repository := &invoiceQueryRepositoryStub{}
	handler := NewInvoiceQueryHandler(application.NewListInvoices(repository), application.NewGetInvoice(repository))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/invoices/not-a-uuid", nil)
	request.SetPathValue("id", "not-a-uuid")
	response := httptest.NewRecorder()

	handler.Get(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
	}
	if repository.getCalls != 0 {
		t.Fatalf("ByID() calls = %d, want 0", repository.getCalls)
	}
	if body := response.Body.String(); !strings.Contains(body, `"type":"INVALID_IDENTIFIER"`) {
		t.Fatalf("body = %s, want INVALID_IDENTIFIER", body)
	}
}
