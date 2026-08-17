package http

import (
	"net/http"

	"github.com/fabioroberto/nfzin/services/billing/internal/application"
	"github.com/fabioroberto/nfzin/services/billing/internal/domain"
)

type InvoiceQueryHandler struct {
	list application.ListInvoices
}

func NewInvoiceQueryHandler(list application.ListInvoices) InvoiceQueryHandler {
	return InvoiceQueryHandler{list: list}
}

func (handler InvoiceQueryHandler) List(response http.ResponseWriter, request *http.Request) {
	result, err := handler.list.Execute(request.Context())
	if err != nil {
		writeProblem(response, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno")
		return
	}
	invoices := make([]invoiceResponse, len(result))
	for index, item := range result {
		items := make([]invoiceItemResponse, len(item.Items))
		for itemIndex, invoiceItem := range item.Items {
			items[itemIndex] = invoiceItemResponse{
				ProductID: invoiceItem.ProductID, ProductCode: invoiceItem.ProductCode,
				Description: invoiceItem.Description, Quantity: invoiceItem.Quantity,
			}
		}
		invoices[index] = invoiceResponse{ID: item.ID, Number: item.Number, Status: domain.InvoiceStatus(item.Status), Items: items}
	}
	writeJSON(response, http.StatusOK, invoices)
}
