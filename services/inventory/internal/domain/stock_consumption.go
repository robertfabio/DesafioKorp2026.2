package domain

import (
	"errors"
	"sort"
	"strings"
)

var (
	ErrEmptyStockConsumption = errors.New("stock consumption has no items")
	ErrInvalidIdempotencyKey = errors.New("invalid idempotency key")
	ErrInvalidInvoiceID      = errors.New("invalid invoice id")
	ErrInvalidProductID      = errors.New("invalid product id")
	ErrInvalidQuantity       = errors.New("invalid quantity")
)

type StockItem struct {
	productID string
	quantity  int64
}

type StockConsumption struct {
	idempotencyKey string
	invoiceID      string
	items          []StockItem
}

func NewStockConsumption(idempotencyKey, invoiceID string, items []StockItem) (StockConsumption, error) {
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	invoiceID = strings.TrimSpace(invoiceID)
	if idempotencyKey == "" {
		return StockConsumption{}, ErrInvalidIdempotencyKey
	}
	if invoiceID == "" {
		return StockConsumption{}, ErrInvalidInvoiceID
	}
	if len(items) == 0 {
		return StockConsumption{}, ErrEmptyStockConsumption
	}

	quantities := make(map[string]int64, len(items))
	for _, item := range items {
		if item.productID == "" {
			return StockConsumption{}, ErrInvalidProductID
		}
		if item.quantity <= 0 {
			return StockConsumption{}, ErrInvalidQuantity
		}
		quantities[item.productID] += item.quantity
	}

	consolidated := make([]StockItem, 0, len(quantities))
	for productID, quantity := range quantities {
		consolidated = append(consolidated, StockItem{productID: productID, quantity: quantity})
	}
	sort.Slice(consolidated, func(left, right int) bool {
		return consolidated[left].productID < consolidated[right].productID
	})

	return StockConsumption{idempotencyKey: idempotencyKey, invoiceID: invoiceID, items: consolidated}, nil
}

func NewStockItem(productID string, quantity int64) StockItem {
	return StockItem{productID: strings.TrimSpace(productID), quantity: quantity}
}

func (item StockItem) ProductID() string { return item.productID }
func (item StockItem) Quantity() int64   { return item.quantity }

func (consumption StockConsumption) IdempotencyKey() string { return consumption.idempotencyKey }
func (consumption StockConsumption) InvoiceID() string      { return consumption.invoiceID }
func (consumption StockConsumption) Items() []StockItem {
	return append([]StockItem(nil), consumption.items...)
}
