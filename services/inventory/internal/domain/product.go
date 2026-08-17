package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidProductCode        = errors.New("invalid product code")
	ErrInvalidProductDescription = errors.New("invalid product description")
	ErrInvalidProductBalance     = errors.New("invalid product balance")
	ErrInsufficientStock         = errors.New("insufficient stock")
)

type Product struct {
	id          string
	code        string
	description string
	balance     int64
}

type StockMovementType string

const StockMovementTypeInitial StockMovementType = "INITIAL"

type StockMovement struct {
	id           string
	productID    string
	typeName     StockMovementType
	quantity     int64
	balanceAfter int64
	occurredAt   time.Time
}

func NewProduct(id, code, description string, initialBalance int64) (Product, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	description = strings.TrimSpace(description)

	if code == "" {
		return Product{}, ErrInvalidProductCode
	}
	if description == "" {
		return Product{}, ErrInvalidProductDescription
	}
	if initialBalance < 0 {
		return Product{}, ErrInvalidProductBalance
	}

	return Product{id: id, code: code, description: description, balance: initialBalance}, nil
}

func NewInitialStockMovement(id string, product Product, occurredAt time.Time) StockMovement {
	return StockMovement{
		id:           id,
		productID:    product.ID(),
		typeName:     StockMovementTypeInitial,
		quantity:     product.Balance(),
		balanceAfter: product.Balance(),
		occurredAt:   occurredAt,
	}
}

func (p Product) ID() string          { return p.id }
func (p Product) Code() string        { return p.code }
func (p Product) Description() string { return p.description }
func (p Product) Balance() int64      { return p.balance }

func (m StockMovement) ID() string              { return m.id }
func (m StockMovement) ProductID() string       { return m.productID }
func (m StockMovement) Type() StockMovementType { return m.typeName }
func (m StockMovement) Quantity() int64         { return m.quantity }
func (m StockMovement) BalanceAfter() int64     { return m.balanceAfter }
func (m StockMovement) OccurredAt() time.Time   { return m.occurredAt }

func (p *Product) Consume(quantity int64) error {
	if quantity <= 0 {
		return ErrInvalidProductBalance
	}
	if quantity > p.balance {
		return ErrInsufficientStock
	}

	p.balance -= quantity
	return nil
}
