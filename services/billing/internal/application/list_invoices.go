package application

import (
	"context"
	"errors"
)

var ErrInvalidPagination = errors.New("invalid pagination")

type InvoiceListItem struct {
	ID               string
	Number           int64
	Status           string
	ProcessingStatus string
	Items            []InvoiceItemListItem
}

type InvoiceItemListItem struct {
	ProductID   string `json:"productId"`
	ProductCode string `json:"productCode"`
	Description string `json:"description"`
	Quantity    int64  `json:"quantity"`
}

type InvoicePage struct {
	Items    []InvoiceListItem
	Page     int
	PageSize int
	Total    int64
}

type InvoiceReader interface {
	List(ctx context.Context, limit, offset int) ([]InvoiceListItem, int64, error)
}

type ListInvoices struct {
	repository InvoiceReader
}

func NewListInvoices(repository InvoiceReader) ListInvoices {
	return ListInvoices{repository: repository}
}

func (useCase ListInvoices) Execute(ctx context.Context, page, pageSize int) (InvoicePage, error) {
	offset, err := invoicePaginationOffset(page, pageSize)
	if err != nil {
		return InvoicePage{}, err
	}

	items, total, err := useCase.repository.List(ctx, pageSize, offset)
	if err != nil {
		return InvoicePage{}, err
	}
	if items == nil {
		items = []InvoiceListItem{}
	}
	return InvoicePage{Items: items, Page: page, PageSize: pageSize, Total: total}, nil
}

func invoicePaginationOffset(page, pageSize int) (int, error) {
	if page < 1 || pageSize < 1 || pageSize > 100 {
		return 0, ErrInvalidPagination
	}
	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/pageSize {
		return 0, ErrInvalidPagination
	}
	return (page - 1) * pageSize, nil
}
