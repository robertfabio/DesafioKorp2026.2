package domain

import "errors"

var (
	ErrInvoiceHasNoItems    = errors.New("invoice has no items")
	ErrInvoiceItemsLocked   = errors.New("invoice items are locked")
	ErrInvoiceNotClosing    = errors.New("invoice is not closing")
	ErrInvoiceNotOpen       = errors.New("invoice is not open")
	ErrInvalidInvoiceID     = errors.New("invalid invoice id")
	ErrInvalidInvoiceNumber = errors.New("invalid invoice number")
	ErrInvalidInvoiceState  = errors.New("invalid invoice state")
	ErrInvalidItemQuantity  = errors.New("invalid item quantity")
	ErrInvalidInvoiceItem   = errors.New("invalid invoice item")
	ErrDuplicateInvoiceItem = errors.New("duplicate invoice item")
)

type InvoiceStatus string

const (
	InvoiceStatusOpen   InvoiceStatus = "OPEN"
	InvoiceStatusClosed InvoiceStatus = "CLOSED"
)

type InvoiceProcessingStatus string

const (
	InvoiceProcessingStatusIdle       InvoiceProcessingStatus = "IDLE"
	InvoiceProcessingStatusProcessing InvoiceProcessingStatus = "PROCESSING"
	InvoiceProcessingStatusFailed     InvoiceProcessingStatus = "FAILED"
	InvoiceProcessingStatusCompleted  InvoiceProcessingStatus = "COMPLETED"
)

type InvoiceItem struct {
	ProductID   string
	ProductCode string
	Description string
	Quantity    int64
}

type Invoice struct {
	id               string
	number           int64
	status           InvoiceStatus
	processingStatus InvoiceProcessingStatus
	items            []InvoiceItem
}

func NewInvoice(id string, number int64) (Invoice, error) {
	if id == "" {
		return Invoice{}, ErrInvalidInvoiceID
	}
	if number < 1 {
		return Invoice{}, ErrInvalidInvoiceNumber
	}
	return Invoice{
		id: id, number: number, status: InvoiceStatusOpen, processingStatus: InvoiceProcessingStatusIdle,
	}, nil
}

func RestoreInvoice(
	id string,
	number int64,
	status InvoiceStatus,
	processingStatus InvoiceProcessingStatus,
	items []InvoiceItem,
) (Invoice, error) {
	invoice, err := NewInvoice(id, number)
	if err != nil {
		return Invoice{}, err
	}
	if !validInvoiceState(status, processingStatus) {
		return Invoice{}, ErrInvalidInvoiceState
	}
	invoice.status = status
	invoice.processingStatus = processingStatus
	invoice.items = append([]InvoiceItem(nil), items...)
	return invoice, nil
}

func validInvoiceState(status InvoiceStatus, processingStatus InvoiceProcessingStatus) bool {
	if status == InvoiceStatusClosed {
		return processingStatus == InvoiceProcessingStatusCompleted
	}
	if status != InvoiceStatusOpen {
		return false
	}
	return processingStatus == InvoiceProcessingStatusIdle ||
		processingStatus == InvoiceProcessingStatusProcessing ||
		processingStatus == InvoiceProcessingStatusFailed
}

func (i *Invoice) AddItem(item InvoiceItem) error {
	if i.status != InvoiceStatusOpen {
		return ErrInvoiceNotOpen
	}
	if i.processingStatus != InvoiceProcessingStatusIdle {
		return ErrInvoiceItemsLocked
	}
	if item.Quantity <= 0 {
		return ErrInvalidItemQuantity
	}
	if item.ProductID == "" || item.ProductCode == "" || item.Description == "" {
		return ErrInvalidInvoiceItem
	}
	for _, current := range i.items {
		if current.ProductID == item.ProductID {
			return ErrDuplicateInvoiceItem
		}
	}

	i.items = append(i.items, item)
	return nil
}

func (i *Invoice) StartClosing() error {
	if i.status == InvoiceStatusClosed && i.processingStatus == InvoiceProcessingStatusCompleted {
		return nil
	}
	if i.status != InvoiceStatusOpen {
		return ErrInvoiceNotOpen
	}
	if len(i.items) == 0 {
		return ErrInvoiceHasNoItems
	}
	if i.processingStatus == InvoiceProcessingStatusProcessing {
		return nil
	}
	if i.processingStatus != InvoiceProcessingStatusIdle && i.processingStatus != InvoiceProcessingStatusFailed {
		return ErrInvalidInvoiceState
	}

	i.processingStatus = InvoiceProcessingStatusProcessing
	return nil
}

func (i *Invoice) CompleteClosing() error {
	if i.status == InvoiceStatusClosed && i.processingStatus == InvoiceProcessingStatusCompleted {
		return nil
	}
	if i.status != InvoiceStatusOpen {
		return ErrInvoiceNotOpen
	}
	if i.processingStatus != InvoiceProcessingStatusProcessing && i.processingStatus != InvoiceProcessingStatusFailed {
		return ErrInvoiceNotClosing
	}

	i.status = InvoiceStatusClosed
	i.processingStatus = InvoiceProcessingStatusCompleted
	return nil
}

func (i *Invoice) FailClosing() error {
	if i.status == InvoiceStatusClosed && i.processingStatus == InvoiceProcessingStatusCompleted {
		return nil
	}
	if i.status != InvoiceStatusOpen {
		return ErrInvoiceNotOpen
	}
	if i.processingStatus == InvoiceProcessingStatusFailed {
		return nil
	}
	if i.processingStatus != InvoiceProcessingStatusProcessing {
		return ErrInvoiceNotClosing
	}

	i.processingStatus = InvoiceProcessingStatusFailed
	return nil
}

func (i Invoice) ID() string                                { return i.id }
func (i Invoice) Number() int64                             { return i.number }
func (i Invoice) Status() InvoiceStatus                     { return i.status }
func (i Invoice) ProcessingStatus() InvoiceProcessingStatus { return i.processingStatus }
func (i Invoice) Items() []InvoiceItem                      { return append([]InvoiceItem(nil), i.items...) }
