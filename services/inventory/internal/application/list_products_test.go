package application

import (
	"context"
	"errors"
	"testing"
)

type productReaderStub struct {
	items  []ProductListItem
	total  int64
	limit  int
	offset int
	calls  int
}

func (stub *productReaderStub) List(_ context.Context, limit, offset int) ([]ProductListItem, int64, error) {
	stub.calls++
	stub.limit = limit
	stub.offset = offset
	return stub.items, stub.total, nil
}

func (stub *productReaderStub) ByID(_ context.Context, id string) (ProductListItem, error) {
	for _, item := range stub.items {
		if item.ID == id {
			return item, nil
		}
	}
	return ProductListItem{}, ErrProductNotFound
}

func TestGetProductReturnsProduct(t *testing.T) {
	repository := &productReaderStub{items: []ProductListItem{{ID: "product-id", Code: "PROD-001"}}}
	useCase := NewGetProduct(repository)

	product, err := useCase.Execute(context.Background(), "product-id")

	if err != nil {
		t.Fatal(err)
	}
	if product.Code != "PROD-001" {
		t.Fatalf("Code = %q, want PROD-001", product.Code)
	}
}

func TestListProductsCalculatesPagination(t *testing.T) {
	repository := &productReaderStub{items: []ProductListItem{{ID: "id"}}, total: 25}
	useCase := NewListProducts(repository)

	page, err := useCase.Execute(context.Background(), 2, 10)

	if err != nil {
		t.Fatal(err)
	}
	if repository.limit != 10 || repository.offset != 10 {
		t.Fatalf("List() pagination = %d/%d, want 10/10", repository.limit, repository.offset)
	}
	if page.Total != 25 || len(page.Items) != 1 {
		t.Fatalf("page = %+v", page)
	}
}

func TestListProductsRejectsInvalidPagination(t *testing.T) {
	repository := &productReaderStub{}
	useCase := NewListProducts(repository)

	_, err := useCase.Execute(context.Background(), 0, 101)

	if !errors.Is(err, ErrInvalidPagination) {
		t.Fatalf("Execute() error = %v, want %v", err, ErrInvalidPagination)
	}
	if repository.calls != 0 {
		t.Fatalf("List() calls = %d, want 0", repository.calls)
	}
}

func TestListProductsRejectsOverflowingOffsetBeforeRepository(t *testing.T) {
	repository := &productReaderStub{}
	useCase := NewListProducts(repository)
	maxInt := int(^uint(0) >> 1)

	_, err := useCase.Execute(context.Background(), maxInt, 100)

	if !errors.Is(err, ErrInvalidPagination) {
		t.Fatalf("Execute() error = %v, want %v", err, ErrInvalidPagination)
	}
	if repository.calls != 0 {
		t.Fatalf("List() calls = %d, want 0", repository.calls)
	}
}
