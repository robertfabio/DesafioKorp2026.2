package inventory

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/fabioroberto/nfzin/services/billing/internal/application"
	"github.com/fabioroberto/nfzin/services/billing/internal/platform"
)

type Client struct {
	baseURL    *url.URL
	httpClient *http.Client
}

type productResponse struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

type stockConsumptionRequest struct {
	InvoiceID string                        `json:"invoiceId"`
	Items     []stockConsumptionItemRequest `json:"items"`
}

type stockConsumptionItemRequest struct {
	ProductID string `json:"productId"`
	Quantity  int64  `json:"quantity"`
}

type problemResponse struct {
	Type   string `json:"type"`
	Detail string `json:"detail"`
}

func NewClient(rawURL string, httpClient *http.Client) (Client, error) {
	baseURL, err := url.Parse(rawURL)
	if err != nil {
		return Client{}, err
	}
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return Client{baseURL: baseURL, httpClient: httpClient}, nil
}

func (client Client) ByID(ctx context.Context, id string) (application.ProductSnapshot, error) {
	endpoint := client.baseURL.JoinPath("api", "v1", "products", id)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return application.ProductSnapshot{}, err
	}
	propagateRequestID(ctx, request)
	response, err := client.httpClient.Do(request)
	if err != nil {
		return application.ProductSnapshot{}, fmt.Errorf("%w: %v", application.ErrProductCatalogUnavailable, err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return application.ProductSnapshot{}, application.ErrProductNotFound
	}
	if response.StatusCode != http.StatusOK {
		return application.ProductSnapshot{}, fmt.Errorf("%w: inventory returned status %d", application.ErrProductCatalogUnavailable, response.StatusCode)
	}
	var product productResponse
	if err := json.NewDecoder(response.Body).Decode(&product); err != nil {
		return application.ProductSnapshot{}, fmt.Errorf("%w: invalid product response: %v", application.ErrProductCatalogUnavailable, err)
	}
	return application.ProductSnapshot{ID: product.ID, Code: product.Code, Description: product.Description}, nil
}

func (client Client) Consume(ctx context.Context, consumption application.StockConsumption) error {
	items := make([]stockConsumptionItemRequest, len(consumption.Items))
	for index, item := range consumption.Items {
		items[index] = stockConsumptionItemRequest{ProductID: item.ProductID, Quantity: item.Quantity}
	}
	body, err := json.Marshal(stockConsumptionRequest{InvoiceID: consumption.InvoiceID, Items: items})
	if err != nil {
		return err
	}

	endpoint := client.baseURL.JoinPath("api", "v1", "stock-consumptions")
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", consumption.IdempotencyKey)
	propagateRequestID(ctx, request)

	response, err := client.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("%w: %v", application.ErrInventoryUnavailable, err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNoContent {
		return nil
	}
	if response.StatusCode >= http.StatusInternalServerError {
		return fmt.Errorf("%w: status %d", application.ErrInventoryUnavailable, response.StatusCode)
	}

	var problem problemResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&problem); err != nil {
		return fmt.Errorf("%w: status %d with invalid problem response", application.ErrStockConsumptionConflict, response.StatusCode)
	}
	switch problem.Type {
	case "INSUFFICIENT_STOCK":
		return fmt.Errorf("%w: %s", application.ErrInsufficientStock, problem.Detail)
	case "IDEMPOTENCY_CONFLICT":
		return fmt.Errorf("%w: %s", application.ErrStockConsumptionConflict, problem.Detail)
	case "CONSUMPTION_IN_PROCESS":
		return fmt.Errorf("%w: %s", application.ErrStockConsumptionInProcess, problem.Detail)
	default:
		return fmt.Errorf("%w: inventory returned %s (%d)", application.ErrStockConsumptionConflict, problem.Type, response.StatusCode)
	}
}

func propagateRequestID(ctx context.Context, request *http.Request) {
	if requestID := platform.RequestIDFromContext(ctx); requestID != "" {
		request.Header.Set("X-Request-ID", requestID)
	}
}
