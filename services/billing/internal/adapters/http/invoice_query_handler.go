package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/fabioroberto/nfzin/services/billing/internal/application"
	"github.com/fabioroberto/nfzin/services/billing/internal/domain"
)

type InvoiceQueryHandler struct {
	list application.ListInvoices
	get  application.GetInvoice
}

type invoicePageResponse struct {
	Items    []invoiceResponse `json:"items"`
	Page     int               `json:"page"`
	PageSize int               `json:"pageSize"`
	Total    int64             `json:"total"`
}

func NewInvoiceQueryHandler(list application.ListInvoices, get application.GetInvoice) InvoiceQueryHandler {
	return InvoiceQueryHandler{list: list, get: get}
}

func (handler InvoiceQueryHandler) Get(response http.ResponseWriter, request *http.Request) {
	invoiceID := request.PathValue("id")
	if !validUUID(invoiceID) {
		writeProblem(response, http.StatusBadRequest, "INVALID_IDENTIFIER", "Identificador inválido")
		return
	}
	result, err := handler.get.Execute(request.Context(), invoiceID)
	if err != nil {
		if errors.Is(err, application.ErrInvoiceNotFound) {
			writeProblem(response, http.StatusNotFound, "INVOICE_NOT_FOUND", "Nota não encontrada")
			return
		}
		writeProblem(response, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno")
		return
	}
	writeJSON(response, http.StatusOK, toInvoiceQueryResponse(result))
}

func (handler InvoiceQueryHandler) List(response http.ResponseWriter, request *http.Request) {
	page, err := invoiceQueryInt(request, "page", 1)
	if err != nil {
		writeProblem(response, http.StatusBadRequest, "INVALID_PAGINATION", "Paginação inválida")
		return
	}
	pageSize, err := invoiceQueryInt(request, "pageSize", 20)
	if err != nil {
		writeProblem(response, http.StatusBadRequest, "INVALID_PAGINATION", "Paginação inválida")
		return
	}

	result, err := handler.list.Execute(request.Context(), page, pageSize)
	if err != nil {
		if errors.Is(err, application.ErrInvalidPagination) {
			writeProblem(response, http.StatusBadRequest, "INVALID_PAGINATION", "Paginação inválida")
			return
		}
		writeProblem(response, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno")
		return
	}
	invoices := make([]invoiceResponse, len(result.Items))
	for index, item := range result.Items {
		invoices[index] = toInvoiceQueryResponse(item)
	}
	writeJSON(response, http.StatusOK, invoicePageResponse{
		Items: invoices, Page: result.Page, PageSize: result.PageSize, Total: result.Total,
	})
}

func invoiceQueryInt(request *http.Request, name string, fallback int) (int, error) {
	value := request.URL.Query().Get(name)
	if value == "" {
		return fallback, nil
	}
	return strconv.Atoi(value)
}

func toInvoiceQueryResponse(item application.InvoiceListItem) invoiceResponse {
	items := make([]invoiceItemResponse, len(item.Items))
	for index, invoiceItem := range item.Items {
		items[index] = invoiceItemResponse{
			ProductID: invoiceItem.ProductID, ProductCode: invoiceItem.ProductCode,
			Description: invoiceItem.Description, Quantity: invoiceItem.Quantity,
		}
	}
	return invoiceResponse{
		ID: item.ID, Number: item.Number, Status: domain.InvoiceStatus(item.Status),
		ProcessingStatus: domain.InvoiceProcessingStatus(item.ProcessingStatus), Items: items,
	}
}
