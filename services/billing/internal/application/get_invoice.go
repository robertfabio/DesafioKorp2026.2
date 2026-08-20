package application

import "context"

type InvoiceFinder interface {
	ByID(ctx context.Context, id string) (InvoiceListItem, error)
}

type GetInvoice struct {
	repository InvoiceFinder
}

func NewGetInvoice(repository InvoiceFinder) GetInvoice {
	return GetInvoice{repository: repository}
}

func (useCase GetInvoice) Execute(ctx context.Context, id string) (InvoiceListItem, error) {
	return useCase.repository.ByID(ctx, id)
}
