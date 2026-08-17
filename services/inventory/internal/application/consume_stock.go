package application

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
)

var (
	ErrIdempotencyConflict  = errors.New("idempotency key reused with different content")
	ErrConsumptionInProcess = errors.New("stock consumption is already processing")
)

type StockConsumer interface {
	Consume(ctx context.Context, consumption domain.StockConsumption, requestHash string) error
}

type ConsumeStockItem struct {
	ProductID string
	Quantity  int64
}

type ConsumeStockCommand struct {
	IdempotencyKey string
	InvoiceID      string
	Items          []ConsumeStockItem
}

type ConsumeStock struct {
	repository StockConsumer
}

func NewConsumeStock(repository StockConsumer) ConsumeStock {
	return ConsumeStock{repository: repository}
}

func (useCase ConsumeStock) Execute(ctx context.Context, command ConsumeStockCommand) error {
	items := make([]domain.StockItem, len(command.Items))
	for index, item := range command.Items {
		items[index] = domain.NewStockItem(item.ProductID, item.Quantity)
	}

	consumption, err := domain.NewStockConsumption(command.IdempotencyKey, command.InvoiceID, items)
	if err != nil {
		return err
	}
	return useCase.repository.Consume(ctx, consumption, consumptionHash(consumption))
}

func consumptionHash(consumption domain.StockConsumption) string {
	hash := sha256.New()
	_, _ = fmt.Fprintf(hash, "%s\n", consumption.InvoiceID())
	for _, item := range consumption.Items() {
		_, _ = fmt.Fprintf(hash, "%s:%d\n", item.ProductID(), item.Quantity())
	}
	return fmt.Sprintf("%x", hash.Sum(nil))
}
