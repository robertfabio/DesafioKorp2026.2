package application

import (
	"context"

	"github.com/fabioroberto/nfzin/services/billing/internal/domain"
)

type InvoiceCreator interface {
	Create(ctx context.Context, invoiceID string) (domain.Invoice, error)
}

type IDGenerator interface {
	New() string
}

type CreateInvoice struct {
	repository InvoiceCreator
	ids        IDGenerator
}

func NewCreateInvoice(repository InvoiceCreator, ids IDGenerator) CreateInvoice {
	return CreateInvoice{repository: repository, ids: ids}
}

func (useCase CreateInvoice) Execute(ctx context.Context) (domain.Invoice, error) {
	return useCase.repository.Create(ctx, useCase.ids.New())
}
