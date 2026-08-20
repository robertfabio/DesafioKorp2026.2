package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/fabioroberto/nfzin/services/inventory/internal/application"
)

type queryRepositoryStub struct{}

func (queryRepositoryStub) List(context.Context, int, int) ([]application.ProductListItem, int64, error) {
	return []application.ProductListItem{{ID: "id", Code: "PROD-001", Description: "Product", Balance: 10}}, 1, nil
}

func (queryRepositoryStub) ByID(context.Context, string) (application.ProductListItem, error) {
	return application.ProductListItem{ID: "id", Code: "PROD-001", Description: "Product", Balance: 10}, nil
}

type queryRepositoryCallSpy struct {
	getCalls  int
	listCalls int
}

func (spy *queryRepositoryCallSpy) List(context.Context, int, int) ([]application.ProductListItem, int64, error) {
	spy.listCalls++
	return nil, 0, nil
}

func (spy *queryRepositoryCallSpy) ByID(context.Context, string) (application.ProductListItem, error) {
	spy.getCalls++
	return application.ProductListItem{}, nil
}

func TestProductQueryHandlerListsProducts(t *testing.T) {
	handler := newQueryHandler()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/products?page=1&pageSize=10", nil)
	response := httptest.NewRecorder()

	handler.List(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if body := response.Body.String(); body == "" || body == "{}\n" {
		t.Fatalf("empty response: %q", body)
	}
}

func TestProductQueryHandlerRejectsInvalidPage(t *testing.T) {
	handler := newQueryHandler()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/products?page=invalid", nil)
	response := httptest.NewRecorder()

	handler.List(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestProductQueryHandlerGetsProduct(t *testing.T) {
	handler := newQueryHandler()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/products/11111111-1111-4111-8111-111111111111", nil)
	request.SetPathValue("id", "11111111-1111-4111-8111-111111111111")
	response := httptest.NewRecorder()

	handler.Get(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
}

func TestProductQueryHandlerRejectsInvalidIdentifierBeforeRepository(t *testing.T) {
	repository := &queryRepositoryCallSpy{}
	handler := NewProductQueryHandler(application.NewListProducts(repository), application.NewGetProduct(repository))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/products/not-a-uuid", nil)
	request.SetPathValue("id", "not-a-uuid")
	response := httptest.NewRecorder()

	handler.Get(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
	}
	if repository.getCalls != 0 {
		t.Fatalf("ByID() calls = %d, want 0", repository.getCalls)
	}
	var problem problemResponse
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatal(err)
	}
	if problem.Type != "INVALID_IDENTIFIER" {
		t.Fatalf("problem type = %q, want INVALID_IDENTIFIER", problem.Type)
	}
}

func TestProductQueryHandlerRejectsOverflowingPaginationBeforeRepository(t *testing.T) {
	repository := &queryRepositoryCallSpy{}
	handler := NewProductQueryHandler(application.NewListProducts(repository), application.NewGetProduct(repository))
	maxInt := int(^uint(0) >> 1)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/products?page="+strconv.Itoa(maxInt)+"&pageSize=100", nil)
	response := httptest.NewRecorder()

	handler.List(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
	}
	if repository.listCalls != 0 {
		t.Fatalf("List() calls = %d, want 0", repository.listCalls)
	}
	var problem problemResponse
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatal(err)
	}
	if problem.Type != "INVALID_PAGINATION" {
		t.Fatalf("problem type = %q, want INVALID_PAGINATION", problem.Type)
	}
}

func newQueryHandler() ProductQueryHandler {
	repository := queryRepositoryStub{}
	return NewProductQueryHandler(application.NewListProducts(repository), application.NewGetProduct(repository))
}
