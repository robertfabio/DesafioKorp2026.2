package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
)

type productCreatorStub struct {
	product  domain.Product
	movement domain.StockMovement
	err      error
	calls    int
}

func (stub *productCreatorStub) Create(_ context.Context, product domain.Product, movement domain.StockMovement) error {
	stub.calls++
	stub.product = product
	stub.movement = movement
	return stub.err
}

type sequenceIDGenerator struct {
	values []string
	index  int
}

func (generator *sequenceIDGenerator) New() string {
	value := generator.values[generator.index]
	generator.index++
	return value
}

type fixedClock struct{ value time.Time }

func (clock fixedClock) Now() time.Time { return clock.value }

func TestCreateProductPersistsProductAndInitialMovement(t *testing.T) {
	repository := &productCreatorStub{}
	ids := &sequenceIDGenerator{values: []string{"product-id", "movement-id"}}
	now := time.Date(2026, 8, 16, 15, 0, 0, 0, time.UTC)
	useCase := NewCreateProduct(repository, ids, fixedClock{value: now})

	product, err := useCase.Execute(context.Background(), CreateProductCommand{
		Code:           " prod-001 ",
		Description:    "Product",
		InitialBalance: 10,
	})

	if err != nil {
		t.Fatal(err)
	}
	if repository.calls != 1 {
		t.Fatalf("Create() calls = %d, want 1", repository.calls)
	}
	if product.Code() != "PROD-001" {
		t.Fatalf("Code() = %q, want PROD-001", product.Code())
	}
	if repository.movement.ProductID() != product.ID() {
		t.Fatalf("movement product ID = %q, want %q", repository.movement.ProductID(), product.ID())
	}
	if repository.movement.Quantity() != 10 || repository.movement.BalanceAfter() != 10 {
		t.Fatalf("initial movement does not represent balance")
	}
	if !repository.movement.OccurredAt().Equal(now) {
		t.Fatalf("OccurredAt() = %s, want %s", repository.movement.OccurredAt(), now)
	}
}

func TestCreateProductDoesNotPersistInvalidProduct(t *testing.T) {
	repository := &productCreatorStub{}
	ids := &sequenceIDGenerator{values: []string{"product-id"}}
	useCase := NewCreateProduct(repository, ids, fixedClock{})

	_, err := useCase.Execute(context.Background(), CreateProductCommand{Description: "Product"})

	if !errors.Is(err, domain.ErrInvalidProductCode) {
		t.Fatalf("Execute() error = %v, want %v", err, domain.ErrInvalidProductCode)
	}
	if repository.calls != 0 {
		t.Fatalf("Create() calls = %d, want 0", repository.calls)
	}
}
