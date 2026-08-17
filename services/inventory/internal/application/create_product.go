package application

import (
	"context"
	"errors"
	"time"

	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
)

var ErrProductCodeConflict = errors.New("product code already exists")

type ProductCreator interface {
	Create(ctx context.Context, product domain.Product, movement domain.StockMovement) error
}

type IDGenerator interface {
	New() string
}

type Clock interface {
	Now() time.Time
}

type CreateProductCommand struct {
	Code           string
	Description    string
	InitialBalance int64
}

type CreateProduct struct {
	repository ProductCreator
	ids        IDGenerator
	clock      Clock
}

func NewCreateProduct(repository ProductCreator, ids IDGenerator, clock Clock) CreateProduct {
	return CreateProduct{repository: repository, ids: ids, clock: clock}
}

func (useCase CreateProduct) Execute(ctx context.Context, command CreateProductCommand) (domain.Product, error) {
	product, err := domain.NewProduct(useCase.ids.New(), command.Code, command.Description, command.InitialBalance)
	if err != nil {
		return domain.Product{}, err
	}

	movement := domain.NewInitialStockMovement(useCase.ids.New(), product, useCase.clock.Now())
	if err := useCase.repository.Create(ctx, product, movement); err != nil {
		return domain.Product{}, err
	}

	return product, nil
}
