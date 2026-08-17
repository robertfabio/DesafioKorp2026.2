package application

import (
	"context"
	"testing"

	"github.com/fabioroberto/nfzin/services/billing/internal/domain"
)

type catalogStub struct{ product ProductSnapshot }

func (stub catalogStub) ByID(context.Context, string) (ProductSnapshot, error) {
	return stub.product, nil
}

type itemAdderStub struct{ item domain.InvoiceItem }

func (stub *itemAdderStub) AddItem(_ context.Context, _ string, item domain.InvoiceItem) (domain.Invoice, error) {
	stub.item = item
	return domain.NewInvoice("invoice-id", 1)
}

func TestAddInvoiceItemUsesInventorySnapshot(t *testing.T) {
	repository := &itemAdderStub{}
	useCase := NewAddInvoiceItem(repository, catalogStub{product: ProductSnapshot{ID: "product-id", Code: "PROD-001", Description: "Product"}})

	_, err := useCase.Execute(context.Background(), AddInvoiceItemCommand{InvoiceID: "invoice-id", ProductID: "product-id", Quantity: 2})

	if err != nil {
		t.Fatal(err)
	}
	if repository.item.ProductCode != "PROD-001" || repository.item.Quantity != 2 {
		t.Fatalf("item = %+v", repository.item)
	}
}
