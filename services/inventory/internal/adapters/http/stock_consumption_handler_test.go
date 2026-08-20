package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fabioroberto/nfzin/services/inventory/internal/application"
	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
)

const (
	stockHTTPInvoiceID  = "33333333-3333-4333-8333-333333333333"
	stockHTTPProductAID = "11111111-1111-4111-8111-111111111111"
)

type stockConsumerHTTPStub struct {
	consumption domain.StockConsumption
	err         error
	calls       int
}

func (stub *stockConsumerHTTPStub) Consume(_ context.Context, consumption domain.StockConsumption, _ string) error {
	stub.calls++
	stub.consumption = consumption
	return stub.err
}

func newStockConsumptionHandler(repository *stockConsumerHTTPStub) StockConsumptionHandler {
	return NewStockConsumptionHandler(application.NewConsumeStock(repository))
}

func TestStockConsumptionHandlerConsumesStock(t *testing.T) {
	repository := &stockConsumerHTTPStub{}
	handler := newStockConsumptionHandler(repository)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/stock-consumptions", bytes.NewBufferString(`{
		"invoiceId":"33333333-3333-4333-8333-333333333333",
		"items":[{"productId":"22222222-2222-4222-8222-222222222222","quantity":1},{"productId":"11111111-1111-4111-8111-111111111111","quantity":2}]
	}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "request-key")
	response := httptest.NewRecorder()

	handler.Create(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusNoContent, response.Body.String())
	}
	if response.Body.Len() != 0 {
		t.Fatalf("body = %q, want empty", response.Body.String())
	}
	if repository.calls != 1 {
		t.Fatalf("Consume() calls = %d, want 1", repository.calls)
	}
	if repository.consumption.IdempotencyKey() != "request-key" || repository.consumption.InvoiceID() != stockHTTPInvoiceID {
		t.Fatalf("consumption = %+v", repository.consumption)
	}
	items := repository.consumption.Items()
	if len(items) != 2 || items[0].ProductID() != stockHTTPProductAID || items[0].Quantity() != 2 {
		t.Fatalf("items = %+v", items)
	}
}

func TestStockConsumptionHandlerRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name           string
		idempotencyKey string
		body           string
	}{
		{name: "missing idempotency key", body: `{"invoiceId":"33333333-3333-4333-8333-333333333333","items":[{"productId":"11111111-1111-4111-8111-111111111111","quantity":1}]}`},
		{name: "malformed body", idempotencyKey: "request-key", body: `{"invoiceId":`},
		{name: "unknown field", idempotencyKey: "request-key", body: `{"invoiceId":"33333333-3333-4333-8333-333333333333","items":[{"productId":"11111111-1111-4111-8111-111111111111","quantity":1}],"unknown":true}`},
		{name: "trailing document", idempotencyKey: "request-key", body: `{"invoiceId":"33333333-3333-4333-8333-333333333333","items":[{"productId":"11111111-1111-4111-8111-111111111111","quantity":1}]} {}`},
		{name: "invalid consumption", idempotencyKey: "request-key", body: `{"invoiceId":"33333333-3333-4333-8333-333333333333","items":[]}`},
		{name: "invalid invoice identifier", idempotencyKey: "request-key", body: `{"invoiceId":"not-a-uuid","items":[{"productId":"11111111-1111-4111-8111-111111111111","quantity":1}]}`},
		{name: "invalid product identifier", idempotencyKey: "request-key", body: `{"invoiceId":"33333333-3333-4333-8333-333333333333","items":[{"productId":"not-a-uuid","quantity":1}]}`},
		{name: "too many items", idempotencyKey: "request-key", body: stockConsumptionBodyWithItems(101)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &stockConsumerHTTPStub{}
			handler := newStockConsumptionHandler(repository)
			request := httptest.NewRequest(http.MethodPost, "/api/v1/stock-consumptions", bytes.NewBufferString(test.body))
			request.Header.Set("Content-Type", "application/json")
			if test.idempotencyKey != "" {
				request.Header.Set("Idempotency-Key", test.idempotencyKey)
			}
			response := httptest.NewRecorder()

			handler.Create(response, request)

			assertStockConsumptionProblem(t, response, http.StatusBadRequest)
			if repository.calls != 0 {
				t.Fatalf("Consume() calls = %d, want 0", repository.calls)
			}
		})
	}
}

func TestStockConsumptionHandlerRejectsUnsupportedMediaType(t *testing.T) {
	repository := &stockConsumerHTTPStub{}
	handler := newStockConsumptionHandler(repository)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/stock-consumptions", bytes.NewBufferString(`{
		"invoiceId":"33333333-3333-4333-8333-333333333333","items":[{"productId":"11111111-1111-4111-8111-111111111111","quantity":1}]
	}`))
	request.Header.Set("Content-Type", "text/plain")
	request.Header.Set("Idempotency-Key", "request-key")
	response := httptest.NewRecorder()

	handler.Create(response, request)

	assertStockConsumptionProblem(t, response, http.StatusUnsupportedMediaType)
	if repository.calls != 0 {
		t.Fatalf("Consume() calls = %d, want 0", repository.calls)
	}
}

func stockConsumptionBodyWithItems(count int) string {
	items := make([]string, count)
	for index := range items {
		items[index] = `{"productId":"11111111-1111-4111-8111-111111111111","quantity":1}`
	}
	return `{"invoiceId":"33333333-3333-4333-8333-333333333333","items":[` + strings.Join(items, ",") + `]}`
}

func TestStockConsumptionHandlerMapsErrors(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantType    string
		wantDetails bool
	}{
		{name: "insufficient stock", err: domain.ErrInsufficientStock, wantStatus: http.StatusConflict, wantType: "INSUFFICIENT_STOCK", wantDetails: true},
		{name: "idempotency conflict", err: application.ErrIdempotencyConflict, wantStatus: http.StatusConflict, wantType: "IDEMPOTENCY_CONFLICT", wantDetails: true},
		{name: "consumption in process", err: application.ErrConsumptionInProcess, wantStatus: http.StatusConflict, wantType: "CONSUMPTION_IN_PROCESS", wantDetails: true},
		{name: "internal failure", err: errors.New("database unavailable"), wantStatus: http.StatusInternalServerError, wantType: "INTERNAL_ERROR"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &stockConsumerHTTPStub{err: test.err}
			handler := newStockConsumptionHandler(repository)
			request := httptest.NewRequest(http.MethodPost, "/api/v1/stock-consumptions", bytes.NewBufferString(`{
				"invoiceId":"33333333-3333-4333-8333-333333333333","items":[{"productId":"11111111-1111-4111-8111-111111111111","quantity":1}]
			}`))
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("Idempotency-Key", "request-key")
			response := httptest.NewRecorder()

			handler.Create(response, request)

			problem := assertStockConsumptionProblem(t, response, test.wantStatus)
			if problem.Type != test.wantType {
				t.Fatalf("type = %q, want %q", problem.Type, test.wantType)
			}
			if test.wantDetails && problem.Detail == "" {
				t.Fatal("detail is empty")
			}
			if !test.wantDetails && problem.Detail != "" {
				t.Fatalf("detail = %q, want empty", problem.Detail)
			}
		})
	}
}

func assertStockConsumptionProblem(t *testing.T, response *httptest.ResponseRecorder, wantStatus int) problemResponse {
	t.Helper()
	if response.Code != wantStatus {
		t.Fatalf("status = %d, want %d: %s", response.Code, wantStatus, response.Body.String())
	}
	if response.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("Content-Type = %q, want application/problem+json", response.Header().Get("Content-Type"))
	}
	var problem problemResponse
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatal(err)
	}
	if problem.Status != wantStatus || problem.Type == "" || problem.Title == "" {
		t.Fatalf("problem = %+v", problem)
	}
	return problem
}
