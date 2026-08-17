package application

import "context"

type InvoiceListItem struct {
	ID     string
	Number int64
	Status string
	Items  []InvoiceItemListItem
}

type InvoiceItemListItem struct {
	ProductID   string `json:"productId"`
	ProductCode string `json:"productCode"`
	Description string `json:"description"`
	Quantity    int64  `json:"quantity"`
}

type InvoiceReader interface {
	List(ctx context.Context, limit int) ([]InvoiceListItem, error)
}

type ListInvoices struct {
	repository InvoiceReader
}

func NewListInvoices(repository InvoiceReader) ListInvoices {
	return ListInvoices{repository: repository}
}

func (useCase ListInvoices) Execute(ctx context.Context) ([]InvoiceListItem, error) {
	items, err := useCase.repository.List(ctx, 100)
	if items == nil {
		items = []InvoiceListItem{}
	}
	return items, err
}
