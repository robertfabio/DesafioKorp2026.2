package application

import (
	"context"
	"errors"
	"testing"

	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
)

type stockConsumerStub struct {
	consumption domain.StockConsumption
	requestHash string
	err         error
	calls       int
}

func (stub *stockConsumerStub) Consume(_ context.Context, consumption domain.StockConsumption, requestHash string) error {
	stub.calls++
	stub.consumption = consumption
	stub.requestHash = requestHash
	return stub.err
}

func TestConsumeStockBuildsValidatedConsumption(t *testing.T) {
	repository := &stockConsumerStub{}
	useCase := NewConsumeStock(repository)

	err := useCase.Execute(context.Background(), ConsumeStockCommand{
		IdempotencyKey: "request-key",
		InvoiceID:      "invoice-id",
		Items: []ConsumeStockItem{
			{ProductID: "product-b", Quantity: 1},
			{ProductID: "product-a", Quantity: 2},
		},
	})

	if err != nil {
		t.Fatal(err)
	}
	if repository.calls != 1 {
		t.Fatalf("Consume() calls = %d, want 1", repository.calls)
	}
	if repository.consumption.Items()[0].ProductID() != "product-a" {
		t.Fatalf("items are not ordered")
	}
	if len(repository.requestHash) != 64 {
		t.Fatalf("request hash length = %d, want 64", len(repository.requestHash))
	}
}

func TestConsumeStockRejectsInvalidCommand(t *testing.T) {
	repository := &stockConsumerStub{}
	useCase := NewConsumeStock(repository)

	err := useCase.Execute(context.Background(), ConsumeStockCommand{})

	if !errors.Is(err, domain.ErrInvalidIdempotencyKey) {
		t.Fatalf("Execute() error = %v, want %v", err, domain.ErrInvalidIdempotencyKey)
	}
	if repository.calls != 0 {
		t.Fatalf("Consume() calls = %d, want 0", repository.calls)
	}
}
