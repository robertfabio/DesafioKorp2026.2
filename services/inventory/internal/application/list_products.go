package application

import (
	"context"
	"errors"
)

var (
	ErrInvalidPagination = errors.New("invalid pagination")
	ErrProductNotFound   = errors.New("product not found")
)

type ProductListItem struct {
	ID          string
	Code        string
	Description string
	Balance     int64
}

type ProductPage struct {
	Items    []ProductListItem
	Page     int
	PageSize int
	Total    int64
}

type ProductReader interface {
	List(ctx context.Context, limit, offset int) ([]ProductListItem, int64, error)
	ByID(ctx context.Context, id string) (ProductListItem, error)
}

type GetProduct struct {
	repository ProductReader
}

func NewGetProduct(repository ProductReader) GetProduct {
	return GetProduct{repository: repository}
}

func (useCase GetProduct) Execute(ctx context.Context, id string) (ProductListItem, error) {
	if id == "" {
		return ProductListItem{}, ErrProductNotFound
	}
	return useCase.repository.ByID(ctx, id)
}

type ListProducts struct {
	repository ProductReader
}

func NewListProducts(repository ProductReader) ListProducts {
	return ListProducts{repository: repository}
}

func (useCase ListProducts) Execute(ctx context.Context, page, pageSize int) (ProductPage, error) {
	offset, err := paginationOffset(page, pageSize)
	if err != nil {
		return ProductPage{}, err
	}

	items, total, err := useCase.repository.List(ctx, pageSize, offset)
	if err != nil {
		return ProductPage{}, err
	}
	if items == nil {
		items = []ProductListItem{}
	}

	return ProductPage{Items: items, Page: page, PageSize: pageSize, Total: total}, nil
}

func paginationOffset(page, pageSize int) (int, error) {
	if page < 1 || pageSize < 1 || pageSize > 100 {
		return 0, ErrInvalidPagination
	}
	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/pageSize {
		return 0, ErrInvalidPagination
	}
	return (page - 1) * pageSize, nil
}
