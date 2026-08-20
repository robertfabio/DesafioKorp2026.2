package application

import (
	"context"
	"time"

	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
)

type StockMovementRecord struct {
	ID           string
	ProductID    string
	Type         domain.StockMovementType
	Quantity     int64
	BalanceAfter int64
	ReferenceID  *string
	OccurredAt   time.Time
}

type StockMovementListItem struct {
	StockMovementRecord
	Direction domain.StockMovementDirection
	Delta     int64
}

type StockMovementPage struct {
	Items    []StockMovementListItem
	Page     int
	PageSize int
	Total    int64
}

type StockMovementReader interface {
	ListByProductID(ctx context.Context, productID string, limit, offset int) ([]StockMovementRecord, int64, error)
}

type ListStockMovements struct {
	repository StockMovementReader
}

func NewListStockMovements(repository StockMovementReader) ListStockMovements {
	return ListStockMovements{repository: repository}
}

func (useCase ListStockMovements) Execute(
	ctx context.Context,
	productID string,
	page, pageSize int,
) (StockMovementPage, error) {
	if productID == "" {
		return StockMovementPage{}, ErrProductNotFound
	}
	offset, err := paginationOffset(page, pageSize)
	if err != nil {
		return StockMovementPage{}, err
	}

	records, total, err := useCase.repository.ListByProductID(ctx, productID, pageSize, offset)
	if err != nil {
		return StockMovementPage{}, err
	}

	items := make([]StockMovementListItem, len(records))
	for index, record := range records {
		direction, err := record.Type.Direction()
		if err != nil {
			return StockMovementPage{}, err
		}
		delta := record.Quantity
		if direction == domain.StockMovementDirectionOut {
			delta = -record.Quantity
		}
		items[index] = StockMovementListItem{StockMovementRecord: record, Direction: direction, Delta: delta}
	}

	return StockMovementPage{Items: items, Page: page, PageSize: pageSize, Total: total}, nil
}
