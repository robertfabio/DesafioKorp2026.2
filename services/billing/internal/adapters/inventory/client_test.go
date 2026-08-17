package inventory

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientGetsProduct(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/api/v1/products/product-id" {
			t.Fatalf("path = %q", request.URL.Path)
		}
		response.Header().Set("Content-Type", "application/json")
		_, _ = response.Write([]byte(`{"id":"product-id","code":"PROD-001","description":"Product"}`))
	}))
	defer server.Close()
	client, err := NewClient(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}

	product, err := client.ByID(context.Background(), "product-id")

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

	if !errors.Is(err, ErrProductNotFound) {
		t.Fatalf("ByID() error = %v, want %v", err, ErrProductNotFound)
	}
}
