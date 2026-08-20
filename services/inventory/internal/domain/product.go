package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxProductCodeLength        = 64
	maxProductDescriptionLength = 255
)

var (
	ErrInvalidProductCode        = errors.New("invalid product code")
	ErrInvalidProductDescription = errors.New("invalid product description")
	ErrInvalidProductBalance     = errors.New("invalid product balance")
	ErrInsufficientStock         = errors.New("insufficient stock")
	ErrUnknownStockMovementType  = errors.New("unknown stock movement type")
)

type Product struct {
	id          string
	code        string
	description string
	balance     int64
}

type StockMovementType string

const (
	StockMovementTypeInitial    StockMovementType = "INITIAL"
	StockMovementTypeOutInvoice StockMovementType = "OUT_INVOICE"
)

type StockMovementDirection string

const (
	StockMovementDirectionIn  StockMovementDirection = "IN"
	StockMovementDirectionOut StockMovementDirection = "OUT"
)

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

	if code == "" || utf8.RuneCountInString(code) > maxProductCodeLength {
		return Product{}, ErrInvalidProductCode
	}
	if description == "" || utf8.RuneCountInString(description) > maxProductDescriptionLength {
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

func (movementType StockMovementType) Direction() (StockMovementDirection, error) {
	switch movementType {
	case StockMovementTypeInitial:
		return StockMovementDirectionIn, nil
	case StockMovementTypeOutInvoice:
		return StockMovementDirectionOut, nil
	default:
		return "", ErrUnknownStockMovementType
	}
}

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
