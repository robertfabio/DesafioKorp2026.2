package domain

import "errors"

var (
	ErrInvoiceHasNoItems    = errors.New("invoice has no items")
	ErrInvoiceNotOpen       = errors.New("invoice is not open")
	ErrInvalidInvoiceID     = errors.New("invalid invoice id")
	ErrInvalidInvoiceNumber = errors.New("invalid invoice number")
	ErrInvalidItemQuantity  = errors.New("invalid item quantity")
	ErrInvalidInvoiceItem   = errors.New("invalid invoice item")
	ErrDuplicateInvoiceItem = errors.New("duplicate invoice item")
)

type InvoiceStatus string

const (
	InvoiceStatusOpen   InvoiceStatus = "OPEN"
	InvoiceStatusClosed InvoiceStatus = "CLOSED"
)

type InvoiceItem struct {
	ProductID   string
	ProductCode string
	Description string
	Quantity    int64
}

type Invoice struct {
	id     string
	number int64
	status InvoiceStatus
	items  []InvoiceItem
}

func NewInvoice(id string, number int64) (Invoice, error) {
	if id == "" {
		return Invoice{}, ErrInvalidInvoiceID
	}
	if number < 1 {
		return Invoice{}, ErrInvalidInvoiceNumber
	}
	return Invoice{id: id, number: number, status: InvoiceStatusOpen}, nil
}

func RestoreInvoice(id string, number int64, status InvoiceStatus, items []InvoiceItem) (Invoice, error) {
	invoice, err := NewInvoice(id, number)
	if err != nil {
		return Invoice{}, err
	}
	if status != InvoiceStatusOpen && status != InvoiceStatusClosed {
		return Invoice{}, ErrInvoiceNotOpen
	}
	invoice.status = status
	invoice.items = append([]InvoiceItem(nil), items...)
	return invoice, nil
}

func (i *Invoice) AddItem(item InvoiceItem) error {
	if i.status != InvoiceStatusOpen {
		return ErrInvoiceNotOpen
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

func (i *Invoice) Close() error {
	if i.status != InvoiceStatusOpen {
		return ErrInvoiceNotOpen
	}
	if len(i.items) == 0 {
		return ErrInvoiceHasNoItems
	}

	i.status = InvoiceStatusClosed
	return nil
}

func (i Invoice) ID() string            { return i.id }
func (i Invoice) Number() int64         { return i.number }
func (i Invoice) Status() InvoiceStatus { return i.status }
func (i Invoice) Items() []InvoiceItem  { return append([]InvoiceItem(nil), i.items...) }
