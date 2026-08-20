package application

import (
	"context"
	"errors"
	"testing"

	"github.com/fabioroberto/nfzin/services/billing/internal/domain"
)

type invoiceClosingRepositoryStub struct {
	invoice        domain.Invoice
	startErr       error
	completeErr    error
	failErr        error
	failContextErr error
	startCalls     int
	completeCalls  int
	failCalls      int
}

func (stub *invoiceClosingRepositoryStub) StartClosing(context.Context, string) (domain.Invoice, error) {
	stub.startCalls++
	if stub.startErr != nil {
		return domain.Invoice{}, stub.startErr
	}
	if err := stub.invoice.StartClosing(); err != nil {
		return domain.Invoice{}, err
	}
	return stub.invoice, nil
}

func (stub *invoiceClosingRepositoryStub) CompleteClosing(context.Context, string) (domain.Invoice, error) {
	stub.completeCalls++
	if stub.completeErr != nil {
		return domain.Invoice{}, stub.completeErr
	}
	if err := stub.invoice.CompleteClosing(); err != nil {
		return domain.Invoice{}, err
	}
	return stub.invoice, nil
}

func (stub *invoiceClosingRepositoryStub) FailClosing(ctx context.Context, _ string) error {
	stub.failCalls++
	stub.failContextErr = ctx.Err()
	if stub.failErr != nil {
		return stub.failErr
	}
	return stub.invoice.FailClosing()
}

type stockConsumerStub struct {
	consumptions []StockConsumption
	errors       []error
	beforeReturn func()
}

func (stub *stockConsumerStub) Consume(_ context.Context, consumption StockConsumption) error {
	stub.consumptions = append(stub.consumptions, consumption)
	if stub.beforeReturn != nil {
		stub.beforeReturn()
	}
	if len(stub.errors) == 0 {
		return nil
	}
	err := stub.errors[0]
	stub.errors = stub.errors[1:]
	return err
}

func invoiceWithItem(t *testing.T) domain.Invoice {
	t.Helper()
	invoice, err := domain.NewInvoice("invoice-id", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := invoice.AddItem(domain.InvoiceItem{ProductID: "product-id", ProductCode: "PROD-001", Description: "Product", Quantity: 2}); err != nil {
		t.Fatal(err)
	}
	return invoice
}

func TestCloseInvoiceConsumesStockBeforeCompleting(t *testing.T) {
	repository := &invoiceClosingRepositoryStub{invoice: invoiceWithItem(t)}
	consumer := &stockConsumerStub{}
	useCase := NewCloseInvoice(repository, consumer)

	closed, err := useCase.Execute(context.Background(), "invoice-id")

	if err != nil {
		t.Fatal(err)
	}
	if closed.Status() != domain.InvoiceStatusClosed || closed.ProcessingStatus() != domain.InvoiceProcessingStatusCompleted {
		t.Fatalf("closed invoice state = %s/%s", closed.Status(), closed.ProcessingStatus())
	}
	if repository.startCalls != 1 || repository.completeCalls != 1 || repository.failCalls != 0 {
		t.Fatalf("repository calls start/complete/fail = %d/%d/%d", repository.startCalls, repository.completeCalls, repository.failCalls)
	}
	if len(consumer.consumptions) != 1 {
		t.Fatalf("Consume() calls = %d, want 1", len(consumer.consumptions))
	}
	consumption := consumer.consumptions[0]
	if consumption.IdempotencyKey != "invoice-close:invoice-id" || consumption.InvoiceID != "invoice-id" {
		t.Fatalf("consumption identity = %+v", consumption)
	}
	if len(consumption.Items) != 1 || consumption.Items[0].ProductID != "product-id" || consumption.Items[0].Quantity != 2 {
		t.Fatalf("consumption items = %+v", consumption.Items)
	}
}

func TestCloseInvoiceMarksFailureAndAllowsSafeRetry(t *testing.T) {
	repository := &invoiceClosingRepositoryStub{invoice: invoiceWithItem(t)}
	consumer := &stockConsumerStub{errors: []error{ErrInventoryUnavailable, nil}}
	useCase := NewCloseInvoice(repository, consumer)

	_, err := useCase.Execute(context.Background(), "invoice-id")

	if !errors.Is(err, ErrInventoryUnavailable) {
		t.Fatalf("first Execute() error = %v, want %v", err, ErrInventoryUnavailable)
	}
	if repository.invoice.Status() != domain.InvoiceStatusOpen || repository.invoice.ProcessingStatus() != domain.InvoiceProcessingStatusFailed {
		t.Fatalf("invoice state after failure = %s/%s", repository.invoice.Status(), repository.invoice.ProcessingStatus())
	}

	closed, err := useCase.Execute(context.Background(), "invoice-id")
	if err != nil {
		t.Fatal(err)
	}
	if closed.Status() != domain.InvoiceStatusClosed || repository.failCalls != 1 {
		t.Fatalf("closed status/fail calls = %s/%d", closed.Status(), repository.failCalls)
	}
	if len(consumer.consumptions) != 2 || consumer.consumptions[0].IdempotencyKey != consumer.consumptions[1].IdempotencyKey {
		t.Fatalf("idempotency keys = %+v", consumer.consumptions)
	}
}

func TestCloseInvoiceAlreadyClosedDoesNotConsumeAgain(t *testing.T) {
	closed, err := domain.RestoreInvoice("invoice-id", 1, domain.InvoiceStatusClosed, domain.InvoiceProcessingStatusCompleted, []domain.InvoiceItem{{
		ProductID: "product-id", ProductCode: "PROD-001", Description: "Product", Quantity: 2,
	}})
	if err != nil {
		t.Fatal(err)
	}
	repository := &invoiceClosingRepositoryStub{invoice: closed}
	consumer := &stockConsumerStub{}

	result, err := NewCloseInvoice(repository, consumer).Execute(context.Background(), "invoice-id")

	if err != nil {
		t.Fatal(err)
	}
	if result.Status() != domain.InvoiceStatusClosed || len(consumer.consumptions) != 0 || repository.completeCalls != 0 {
		t.Fatalf("result/calls = %s/%d/%d", result.Status(), len(consumer.consumptions), repository.completeCalls)
	}
}

func TestCloseInvoiceDoesNotConsumeWhenReservationFails(t *testing.T) {
	repository := &invoiceClosingRepositoryStub{startErr: ErrInvoiceNotFound}
	consumer := &stockConsumerStub{}

	_, err := NewCloseInvoice(repository, consumer).Execute(context.Background(), "missing")

	if !errors.Is(err, ErrInvoiceNotFound) {
		t.Fatalf("Execute() error = %v, want %v", err, ErrInvoiceNotFound)
	}
	if len(consumer.consumptions) != 0 {
		t.Fatalf("Consume() calls = %d, want 0", len(consumer.consumptions))
	}
}

func TestCloseInvoicePersistsFailureAfterRequestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	repository := &invoiceClosingRepositoryStub{invoice: invoiceWithItem(t)}
	consumer := &stockConsumerStub{errors: []error{ErrInventoryUnavailable}, beforeReturn: cancel}

	_, err := NewCloseInvoice(repository, consumer).Execute(ctx, "invoice-id")

	if !errors.Is(err, ErrInventoryUnavailable) {
		t.Fatalf("Execute() error = %v, want %v", err, ErrInventoryUnavailable)
	}
	if repository.failContextErr != nil {
		t.Fatalf("FailClosing() context error = %v, want nil", repository.failContextErr)
	}
}
