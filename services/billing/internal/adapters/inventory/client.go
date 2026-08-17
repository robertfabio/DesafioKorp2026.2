package inventory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/fabioroberto/nfzin/services/billing/internal/application"
)

var ErrProductNotFound = errors.New("product not found")

type Client struct {
	baseURL    *url.URL
	httpClient *http.Client
}

type productResponse struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

func NewClient(rawURL string, httpClient *http.Client) (Client, error) {
	baseURL, err := url.Parse(rawURL)
	if err != nil {
		return Client{}, err
	}
	return Client{baseURL: baseURL, httpClient: httpClient}, nil
}

func (client Client) ByID(ctx context.Context, id string) (application.ProductSnapshot, error) {
	endpoint := client.baseURL.JoinPath("api", "v1", "products", id)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return application.ProductSnapshot{}, err
	}
	response, err := client.httpClient.Do(request)
	if err != nil {
		return application.ProductSnapshot{}, err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return application.ProductSnapshot{}, ErrProductNotFound
	}
	if response.StatusCode != http.StatusOK {
		return application.ProductSnapshot{}, fmt.Errorf("inventory returned status %d", response.StatusCode)
	}
	var product productResponse
	if err := json.NewDecoder(response.Body).Decode(&product); err != nil {
		return application.ProductSnapshot{}, err
	}
	return application.ProductSnapshot{ID: product.ID, Code: product.Code, Description: product.Description}, nil
}
