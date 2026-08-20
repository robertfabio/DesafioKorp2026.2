package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/fabioroberto/nfzin/services/inventory/internal/application"
	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
)

type movementQueryRepositoryStub struct {
	records []application.StockMovementRecord
	total   int64
	err     error
}

type movementQueryRepositoryCallSpy struct{ calls int }

func (spy *movementQueryRepositoryCallSpy) ListByProductID(
	context.Context,
	string,
	int,
	int,
) ([]application.StockMovementRecord, int64, error) {
	spy.calls++
	return nil, 0, nil
}

func (stub movementQueryRepositoryStub) ListByProductID(
	context.Context,
	string,
	int,
	int,
) ([]application.StockMovementRecord, int64, error) {
	return stub.records, stub.total, stub.err
}

func TestStockMovementQueryHandlerListsLedger(t *testing.T) {
	referenceID := "5cb086ab-c617-483a-a1ed-e408db05dadd"
	handler := NewStockMovementQueryHandler(application.NewListStockMovements(movementQueryRepositoryStub{
		total: 1,
		records: []application.StockMovementRecord{{
			ID: "movement-id", ProductID: "product-id", Type: domain.StockMovementTypeOutInvoice,
			Quantity: 2, BalanceAfter: 3, ReferenceID: &referenceID,
			OccurredAt: time.Date(2026, time.August, 18, 12, 30, 0, 0, time.UTC),
		}},
	}))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/products/product-id/movements?page=1&pageSize=20", nil)
	request.SetPathValue("id", "11111111-1111-4111-8111-111111111111")
	response := httptest.NewRecorder()

	handler.List(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	var body struct {
		Items []struct {
			Type         string  `json:"type"`
			Direction    string  `json:"direction"`
			Quantity     int64   `json:"quantity"`
			Delta        int64   `json:"delta"`
			BalanceAfter int64   `json:"balanceAfter"`
			ReferenceID  *string `json:"referenceId"`
			OccurredAt   string  `json:"occurredAt"`
		} `json:"items"`
		Page     int   `json:"page"`
		PageSize int   `json:"pageSize"`
		Total    int64 `json:"total"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(body.Items))
	}
	item := body.Items[0]
	if item.Type != "OUT_INVOICE" || item.Direction != "OUT" || item.Quantity != 2 || item.Delta != -2 || item.BalanceAfter != 3 {
		t.Fatalf("movement = %+v", item)
	}
	if item.ReferenceID == nil || *item.ReferenceID != referenceID || item.OccurredAt != "2026-08-18T12:30:00Z" {
		t.Fatalf("movement metadata = %+v", item)
	}
	if body.Page != 1 || body.PageSize != 20 || body.Total != 1 {
		t.Fatalf("page metadata = %+v", body)
	}
}

func TestStockMovementQueryHandlerRejectsInvalidPagination(t *testing.T) {
	handler := NewStockMovementQueryHandler(application.NewListStockMovements(movementQueryRepositoryStub{}))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/products/product-id/movements?page=invalid", nil)
	request.SetPathValue("id", "11111111-1111-4111-8111-111111111111")
	response := httptest.NewRecorder()

	handler.List(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestStockMovementQueryHandlerReturnsProductNotFound(t *testing.T) {
	handler := NewStockMovementQueryHandler(application.NewListStockMovements(movementQueryRepositoryStub{err: application.ErrProductNotFound}))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/products/missing/movements", nil)
	request.SetPathValue("id", "11111111-1111-4111-8111-111111111111")
	response := httptest.NewRecorder()

	handler.List(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
	var problem problemResponse
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatal(err)
	}
	if problem.Type != "PRODUCT_NOT_FOUND" {
		t.Fatalf("problem = %+v", problem)
	}
}

func TestStockMovementQueryHandlerRejectsInvalidIdentifierBeforeRepository(t *testing.T) {
	repository := &movementQueryRepositoryCallSpy{}
	handler := NewStockMovementQueryHandler(application.NewListStockMovements(repository))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/products/not-a-uuid/movements", nil)
	request.SetPathValue("id", "not-a-uuid")
	response := httptest.NewRecorder()

	handler.List(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
	}
	if repository.calls != 0 {
		t.Fatalf("ListByProductID() calls = %d, want 0", repository.calls)
	}
	var problem problemResponse
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatal(err)
	}
	if problem.Type != "INVALID_IDENTIFIER" {
		t.Fatalf("problem type = %q, want INVALID_IDENTIFIER", problem.Type)
	}
}

func TestStockMovementQueryHandlerRejectsOverflowingPaginationBeforeRepository(t *testing.T) {
	repository := &movementQueryRepositoryCallSpy{}
	handler := NewStockMovementQueryHandler(application.NewListStockMovements(repository))
	maxInt := int(^uint(0) >> 1)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/products/11111111-1111-4111-8111-111111111111/movements?page="+strconv.Itoa(maxInt)+"&pageSize=100", nil)
	request.SetPathValue("id", "11111111-1111-4111-8111-111111111111")
	response := httptest.NewRecorder()

	handler.List(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
	}
	if repository.calls != 0 {
		t.Fatalf("ListByProductID() calls = %d, want 0", repository.calls)
	}
	var problem problemResponse
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatal(err)
	}
	if problem.Type != "INVALID_PAGINATION" {
		t.Fatalf("problem type = %q, want INVALID_PAGINATION", problem.Type)
	}
}
