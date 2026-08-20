package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestNewProduct(t *testing.T) {
	tests := []struct {
		name        string
		code        string
		description string
		balance     int64
		wantErr     error
	}{
		{name: "valid", code: "PROD-001", description: "Product", balance: 10},
		{name: "trim values", code: " PROD-001 ", description: " Product ", balance: 0},
		{name: "empty code", description: "Product", wantErr: ErrInvalidProductCode},
		{name: "code at maximum length", code: strings.Repeat("A", 64), description: "Product"},
		{name: "code above maximum length", code: strings.Repeat("A", 65), description: "Product", wantErr: ErrInvalidProductCode},
		{name: "empty description", code: "PROD-001", wantErr: ErrInvalidProductDescription},
		{name: "description at maximum length", code: "PROD-001", description: strings.Repeat("á", 255)},
		{name: "description above maximum length", code: "PROD-001", description: strings.Repeat("á", 256), wantErr: ErrInvalidProductDescription},
		{name: "negative balance", code: "PROD-001", description: "Product", balance: -1, wantErr: ErrInvalidProductBalance},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			product, err := NewProduct("product-id", tt.code, tt.description, tt.balance)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewProduct() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && product.Balance() != tt.balance {
				t.Fatalf("Balance() = %d, want %d", product.Balance(), tt.balance)
			}
			if tt.wantErr == nil && product.Code() != strings.ToUpper(strings.TrimSpace(tt.code)) {
				t.Fatalf("Code() = %q, want %q", product.Code(), strings.ToUpper(strings.TrimSpace(tt.code)))
			}
		})
	}
}

func TestProductConsume(t *testing.T) {
	product, err := NewProduct("product-id", "PROD-001", "Product", 1)
	if err != nil {
		t.Fatal(err)
	}

	if err := product.Consume(1); err != nil {
		t.Fatalf("Consume() error = %v", err)
	}
	if product.Balance() != 0 {
		t.Fatalf("Balance() = %d, want 0", product.Balance())
	}
	if err := product.Consume(1); !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("Consume() error = %v, want %v", err, ErrInsufficientStock)
	}
}

func TestStockMovementTypeClassifiesDirection(t *testing.T) {
	tests := []struct {
		name          string
		movementType  StockMovementType
		wantDirection StockMovementDirection
	}{
		{name: "initial balance is an entry", movementType: StockMovementTypeInitial, wantDirection: StockMovementDirectionIn},
		{name: "invoice consumption is an exit", movementType: StockMovementTypeOutInvoice, wantDirection: StockMovementDirectionOut},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			direction, err := test.movementType.Direction()
			if err != nil {
				t.Fatal(err)
			}
			if direction != test.wantDirection {
				t.Fatalf("Direction() = %q, want %q", direction, test.wantDirection)
			}
		})
	}
}

func TestStockMovementTypeRejectsUnknownDirection(t *testing.T) {
	_, err := StockMovementType("UNKNOWN").Direction()

	if !errors.Is(err, ErrUnknownStockMovementType) {
		t.Fatalf("Direction() error = %v, want %v", err, ErrUnknownStockMovementType)
	}
}
