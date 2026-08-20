package application

import (
	"context"
	"errors"

	"github.com/fabioroberto/nfzin/services/billing/internal/domain"
)

var (
	ErrInvoiceNotFound           = errors.New("invoice not found")
	ErrProductNotFound           = errors.New("product not found")
	ErrProductCatalogUnavailable = errors.New("product catalog unavailable")
)

type ProductSnapshot struct {
	ID          string
	Code        string
	Description string
}

type ProductCatalog interface {
	ByID(ctx context.Context, id string) (ProductSnapshot, error)
}

type InvoiceItemAdder interface {
	AddItem(ctx context.Context, invoiceID string, item domain.InvoiceItem) (domain.Invoice, error)
}

type AddInvoiceItemCommand struct {
	InvoiceID string
	ProductID string
	Quantity  int64
}

type AddInvoiceItem struct {
	repository InvoiceItemAdder
	catalog    ProductCatalog
}

func NewAddInvoiceItem(repository InvoiceItemAdder, catalog ProductCatalog) AddInvoiceItem {
	return AddInvoiceItem{repository: repository, catalog: catalog}
}

func (useCase AddInvoiceItem) Execute(ctx context.Context, command AddInvoiceItemCommand) (domain.Invoice, error) {
	product, err := useCase.catalog.ByID(ctx, command.ProductID)
	if err != nil {
		return domain.Invoice{}, err
	}
	return useCase.repository.AddItem(ctx, command.InvoiceID, domain.InvoiceItem{
		ProductID: product.ID, ProductCode: product.Code, Description: product.Description, Quantity: command.Quantity,
	})
}
