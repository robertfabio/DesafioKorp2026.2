package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fabioroberto/nfzin/services/inventory/internal/application"
	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
)

type repositoryStub struct {
	err error
}

func (stub repositoryStub) Create(context.Context, domain.Product, domain.StockMovement) error {
	return stub.err
}

type idGeneratorStub struct{ next int }

func (generator *idGeneratorStub) New() string {
	generator.next++
	if generator.next == 1 {
		return "11111111-1111-4111-8111-111111111111"
	}
	return "22222222-2222-4222-8222-222222222222"
}

type clockStub struct{}

func (clockStub) Now() time.Time { return time.Date(2026, 8, 16, 15, 0, 0, 0, time.UTC) }

func newProductHandler(repository repositoryStub) ProductHandler {
	return NewProductHandler(application.NewCreateProduct(repository, &idGeneratorStub{}, clockStub{}))
}

func TestProductHandlerCreatesProduct(t *testing.T) {
	handler := newProductHandler(repositoryStub{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewBufferString(`{
		"code":"prod-001","description":"Product","initialBalance":10
	}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.Create(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	var body productResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Code != "PROD-001" || body.Balance != 10 {
		t.Fatalf("response = %+v", body)
	}
}

func TestProductHandlerRejectsUnknownField(t *testing.T) {
	handler := newProductHandler(repositoryStub{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewBufferString(`{
		"code":"PROD-001","description":"Product","initialBalance":10,"unknown":true
	}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.Create(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if response.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("Content-Type = %q", response.Header().Get("Content-Type"))
	}
}

func TestProductHandlerRejectsTrailingJSONDocument(t *testing.T) {
	handler := newProductHandler(repositoryStub{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewBufferString(`{
		"code":"PROD-001","description":"Product","initialBalance":10
	} {}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.Create(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if response.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("Content-Type = %q", response.Header().Get("Content-Type"))
	}
}

func TestProductHandlerRejectsUnsupportedMediaType(t *testing.T) {
	handler := newProductHandler(repositoryStub{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewBufferString(`{
		"code":"PROD-001","description":"Product","initialBalance":10
	}`))
	request.Header.Set("Content-Type", "text/plain")
	response := httptest.NewRecorder()

	handler.Create(response, request)

	if response.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnsupportedMediaType)
	}
}

func TestProductHandlerRejectsOversizedBody(t *testing.T) {
	handler := newProductHandler(repositoryStub{})
	body := `{"code":"PROD-001","description":"` + strings.Repeat("a", (1<<20)+1) + `","initialBalance":10}`
	request := httptest.NewRequest(http.MethodPost, "/api/v1/products", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.Create(response, request)

	if response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestProductHandlerMapsCodeConflict(t *testing.T) {
	handler := newProductHandler(repositoryStub{err: application.ErrProductCodeConflict})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewBufferString(`{
		"code":"PROD-001","description":"Product","initialBalance":10
	}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.Create(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusConflict)
	}
}
