package inventory

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fabioroberto/nfzin/services/billing/internal/application"
	"github.com/fabioroberto/nfzin/services/billing/internal/platform"
)

func TestClientGetsProduct(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/api/v1/products/product-id" {
			t.Fatalf("path = %q", request.URL.Path)
		}
		if requestID := request.Header.Get("X-Request-ID"); requestID != "request-123" {
			t.Fatalf("X-Request-ID = %q", requestID)
		}
		response.Header().Set("Content-Type", "application/json")
		_, _ = response.Write([]byte(`{"id":"product-id","code":"PROD-001","description":"Product"}`))
	}))
	defer server.Close()
	client, err := NewClient(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}

	ctx := platform.ContextWithRequestID(context.Background(), "request-123")
	product, err := client.ByID(ctx, "product-id")

	if err != nil {
		t.Fatal(err)
	}
	if product.Code != "PROD-001" {
		t.Fatalf("Code = %q, want PROD-001", product.Code)
	}
}

func TestClientMapsNotFound(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	client, err := NewClient(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.ByID(context.Background(), "missing")

	if !errors.Is(err, application.ErrProductNotFound) {
		t.Fatalf("ByID() error = %v, want %v", err, application.ErrProductNotFound)
	}
}

func TestClientMapsProductNetworkFailureToCatalogUnavailable(t *testing.T) {
	client, err := NewClient("http://inventory.invalid", &http.Client{Transport: roundTripperFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("connection refused")
	})})
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.ByID(context.Background(), "product-id")

	if !errors.Is(err, application.ErrProductCatalogUnavailable) {
		t.Fatalf("ByID() error = %v, want %v", err, application.ErrProductCatalogUnavailable)
	}
}

func TestClientConsumesStockWithDeterministicRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/api/v1/stock-consumptions" {
			t.Fatalf("request = %s %s", request.Method, request.URL.Path)
		}
		if key := request.Header.Get("Idempotency-Key"); key != "invoice-close:invoice-id" {
			t.Fatalf("Idempotency-Key = %q", key)
		}
		if requestID := request.Header.Get("X-Request-ID"); requestID != "request-123" {
			t.Fatalf("X-Request-ID = %q", requestID)
		}
		if contentType := request.Header.Get("Content-Type"); contentType != "application/json" {
			t.Fatalf("Content-Type = %q", contentType)
		}
		var input struct {
			InvoiceID string `json:"invoiceId"`
			Items     []struct {
				ProductID string `json:"productId"`
				Quantity  int64  `json:"quantity"`
			} `json:"items"`
		}
		if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
			t.Fatal(err)
		}
		if input.InvoiceID != "invoice-id" || len(input.Items) != 1 || input.Items[0].ProductID != "product-id" || input.Items[0].Quantity != 2 {
			t.Fatalf("input = %+v", input)
		}
		response.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	client, err := NewClient(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}

	ctx := platform.ContextWithRequestID(context.Background(), "request-123")
	err = client.Consume(ctx, application.StockConsumption{
		IdempotencyKey: "invoice-close:invoice-id",
		InvoiceID:      "invoice-id",
		Items:          []application.StockConsumptionItem{{ProductID: "product-id", Quantity: 2}},
	})

	if err != nil {
		t.Fatal(err)
	}
}

func TestClientMapsStockConsumptionProblems(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		problem string
		wantErr error
	}{
		{name: "insufficient stock", status: http.StatusConflict, problem: "INSUFFICIENT_STOCK", wantErr: application.ErrInsufficientStock},
		{name: "idempotency conflict", status: http.StatusConflict, problem: "IDEMPOTENCY_CONFLICT", wantErr: application.ErrStockConsumptionConflict},
		{name: "consumption processing", status: http.StatusConflict, problem: "CONSUMPTION_IN_PROCESS", wantErr: application.ErrStockConsumptionInProcess},
		{name: "inventory internal error", status: http.StatusInternalServerError, problem: "INTERNAL_ERROR", wantErr: application.ErrInventoryUnavailable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
				response.Header().Set("Content-Type", "application/problem+json")
				response.WriteHeader(test.status)
				_ = json.NewEncoder(response).Encode(map[string]any{"type": test.problem, "title": "failure", "status": test.status})
			}))
			defer server.Close()
			client, err := NewClient(server.URL, server.Client())
			if err != nil {
				t.Fatal(err)
			}

			err = client.Consume(context.Background(), application.StockConsumption{
				IdempotencyKey: "invoice-close:invoice-id",
				InvoiceID:      "invoice-id",
				Items:          []application.StockConsumptionItem{{ProductID: "product-id", Quantity: 1}},
			})

			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Consume() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestClientMapsNetworkFailureToInventoryUnavailable(t *testing.T) {
	client, err := NewClient("http://inventory.invalid", &http.Client{Transport: roundTripperFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("connection refused")
	})})
	if err != nil {
		t.Fatal(err)
	}

	err = client.Consume(context.Background(), application.StockConsumption{
		IdempotencyKey: "invoice-close:invoice-id",
		InvoiceID:      "invoice-id",
		Items:          []application.StockConsumptionItem{{ProductID: "product-id", Quantity: 1}},
	})

	if !errors.Is(err, application.ErrInventoryUnavailable) {
		t.Fatalf("Consume() error = %v, want %v", err, application.ErrInventoryUnavailable)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (function roundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return function(request)
}
