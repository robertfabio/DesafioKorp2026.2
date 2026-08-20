package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fabioroberto/nfzin/services/billing/internal/domain"
)

const failurePersistenceTimeout = 3 * time.Second

var (
	ErrInsufficientStock         = errors.New("insufficient stock")
	ErrInventoryUnavailable      = errors.New("inventory unavailable")
	ErrStockConsumptionConflict  = errors.New("stock consumption conflict")
	ErrStockConsumptionInProcess = errors.New("stock consumption in process")
)

type StockConsumptionItem struct {
	ProductID string
	Quantity  int64
}

type StockConsumption struct {
	IdempotencyKey string
	InvoiceID      string
	Items          []StockConsumptionItem
}

type StockConsumer interface {
	Consume(ctx context.Context, consumption StockConsumption) error
}

type InvoiceClosingRepository interface {
	StartClosing(ctx context.Context, invoiceID string) (domain.Invoice, error)
	CompleteClosing(ctx context.Context, invoiceID string) (domain.Invoice, error)
	FailClosing(ctx context.Context, invoiceID string) error
}

type CloseInvoice struct {
	repository InvoiceClosingRepository
	stock      StockConsumer
}

func NewCloseInvoice(repository InvoiceClosingRepository, stock StockConsumer) CloseInvoice {
	return CloseInvoice{repository: repository, stock: stock}
}

func (useCase CloseInvoice) Execute(ctx context.Context, invoiceID string) (domain.Invoice, error) {
	invoice, err := useCase.repository.StartClosing(ctx, invoiceID)
	if err != nil {
		return domain.Invoice{}, err
	}
	if invoice.Status() == domain.InvoiceStatusClosed {
		return invoice, nil
	}

	items := make([]StockConsumptionItem, len(invoice.Items()))
	for index, item := range invoice.Items() {
		items[index] = StockConsumptionItem{ProductID: item.ProductID, Quantity: item.Quantity}
	}
	err = useCase.stock.Consume(ctx, StockConsumption{
		IdempotencyKey: "invoice-close:" + invoice.ID(),
		InvoiceID:      invoice.ID(),
		Items:          items,
	})
	if err != nil {
		failureContext, cancel := context.WithTimeout(context.WithoutCancel(ctx), failurePersistenceTimeout)
		defer cancel()
		if failErr := useCase.repository.FailClosing(failureContext, invoice.ID()); failErr != nil {
			return domain.Invoice{}, errors.Join(err, fmt.Errorf("mark invoice closing as failed: %w", failErr))
		}
		return domain.Invoice{}, err
	}

	return useCase.repository.CompleteClosing(ctx, invoice.ID())
}
