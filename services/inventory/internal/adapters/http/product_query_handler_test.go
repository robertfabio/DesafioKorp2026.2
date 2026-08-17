package http

import (
	"context"
	"net/http"
	"net/http/httptest"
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
	request := httptest.NewRequest(http.MethodGet, "/api/v1/products/id", nil)
	request.SetPathValue("id", "id")
	response := httptest.NewRecorder()

	handler.Get(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
}

func newQueryHandler() ProductQueryHandler {
	repository := queryRepositoryStub{}
	return NewProductQueryHandler(application.NewListProducts(repository), application.NewGetProduct(repository))
}
