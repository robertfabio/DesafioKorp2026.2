package domain

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func TestStockConsumptionConsolidatesAndSortsItems(t *testing.T) {
	consumption, err := NewStockConsumption("key", "invoice-id", []StockItem{
		NewStockItem("product-b", 1),
		NewStockItem("product-a", 2),
		NewStockItem("product-b", 3),
	})
	if err != nil {
		t.Fatal(err)
	}

	items := consumption.Items()
	if len(items) != 2 {
		t.Fatalf("len(Items()) = %d, want 2", len(items))
	}
	if items[0].ProductID() != "product-a" || items[0].Quantity() != 2 {
		t.Fatalf("first item = %+v", items[0])
	}
	if items[1].ProductID() != "product-b" || items[1].Quantity() != 4 {
		t.Fatalf("second item = %+v", items[1])
	}
}

func TestStockConsumptionRejectsInvalidItems(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		invoice string
		items   []StockItem
		wantErr error
	}{
		{name: "empty items", key: "key", invoice: "invoice", wantErr: ErrEmptyStockConsumption},
		{name: "empty key", invoice: "invoice", items: []StockItem{NewStockItem("product", 1)}, wantErr: ErrInvalidIdempotencyKey},
		{name: "key above maximum length", key: strings.Repeat("k", 256), invoice: "invoice", items: []StockItem{NewStockItem("product", 1)}, wantErr: ErrInvalidIdempotencyKey},
		{name: "empty invoice", key: "key", items: []StockItem{NewStockItem("product", 1)}, wantErr: ErrInvalidInvoiceID},
		{name: "empty product", key: "key", invoice: "invoice", items: []StockItem{NewStockItem("", 1)}, wantErr: ErrInvalidProductID},
		{name: "zero quantity", key: "key", invoice: "invoice", items: []StockItem{NewStockItem("product", 0)}, wantErr: ErrInvalidQuantity},
		{name: "quantity sum overflows", key: "key", invoice: "invoice", items: []StockItem{NewStockItem("product", math.MaxInt64), NewStockItem("product", 1)}, wantErr: ErrInvalidQuantity},
		{name: "too many items", key: "key", invoice: "invoice", items: repeatedStockItems(101), wantErr: ErrTooManyStockItems},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewStockConsumption(tt.key, tt.invoice, tt.items)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewStockConsumption() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestStockConsumptionAcceptsDocumentedLimits(t *testing.T) {
	consumption, err := NewStockConsumption(strings.Repeat("k", 255), "invoice", repeatedStockItems(100))
	if err != nil {
		t.Fatal(err)
	}
	if items := consumption.Items(); len(items) != 1 || items[0].Quantity() != 100 {
		t.Fatalf("Items() = %+v, want one consolidated item with quantity 100", items)
	}
}

func repeatedStockItems(count int) []StockItem {
	items := make([]StockItem, count)
	for index := range items {
		items[index] = NewStockItem("product", 1)
	}
	return items
}
