package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/fabioroberto/nfzin/services/billing/internal/application"
	"github.com/fabioroberto/nfzin/services/billing/internal/domain"
)

type InvoiceHandler struct {
	create application.CreateInvoice
	add    application.AddInvoiceItem
}

type addInvoiceItemRequest struct {
	ProductID string `json:"productId"`
	Quantity  int64  `json:"quantity"`
}

type invoiceResponse struct {
	ID     string                `json:"id"`
	Number int64                 `json:"number"`
	Status domain.InvoiceStatus  `json:"status"`
	Items  []invoiceItemResponse `json:"items"`
}

type invoiceItemResponse struct {
	ProductID   string `json:"productId"`
	ProductCode string `json:"productCode"`
	Description string `json:"description"`
	Quantity    int64  `json:"quantity"`
}

func NewInvoiceHandler(create application.CreateInvoice, add application.AddInvoiceItem) InvoiceHandler {
	return InvoiceHandler{create: create, add: add}
}

func (handler InvoiceHandler) AddItem(response http.ResponseWriter, request *http.Request) {
	var input addInvoiceItemRequest
	decoder := json.NewDecoder(http.MaxBytesReader(response, request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeProblem(response, http.StatusBadRequest, "INVALID_REQUEST", "Requisição inválida")
		return
	}
	invoice, err := handler.add.Execute(request.Context(), application.AddInvoiceItemCommand{InvoiceID: request.PathValue("id"), ProductID: input.ProductID, Quantity: input.Quantity})
	if err != nil {
		switch {
		case errors.Is(err, application.ErrInvoiceNotFound):
			writeProblem(response, http.StatusNotFound, "INVOICE_NOT_FOUND", "Nota não encontrada")
		case errors.Is(err, domain.ErrInvoiceNotOpen), errors.Is(err, domain.ErrDuplicateInvoiceItem):
			writeProblem(response, http.StatusConflict, "INVOICE_ITEM_CONFLICT", "Item não permitido")
		case errors.Is(err, domain.ErrInvalidItemQuantity), errors.Is(err, domain.ErrInvalidInvoiceItem):
			writeProblem(response, http.StatusBadRequest, "INVALID_INVOICE_ITEM", "Item inválido")
		default:
			writeProblem(response, http.StatusBadGateway, "INVENTORY_UNAVAILABLE", "Estoque indisponível")
		}
		return
	}
	writeJSON(response, http.StatusOK, toInvoiceResponse(invoice))
}

func toInvoiceResponse(invoice domain.Invoice) invoiceResponse {
	items := make([]invoiceItemResponse, len(invoice.Items()))
	for index, item := range invoice.Items() {
		items[index] = invoiceItemResponse{ProductID: item.ProductID, ProductCode: item.ProductCode, Description: item.Description, Quantity: item.Quantity}
	}
	return invoiceResponse{ID: invoice.ID(), Number: invoice.Number(), Status: invoice.Status(), Items: items}
}

func (handler InvoiceHandler) Create(response http.ResponseWriter, request *http.Request) {
	invoice, err := handler.create.Execute(request.Context())
	if err != nil {
		writeProblem(response, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno")
		return
	}
	writeJSON(response, http.StatusCreated, invoiceResponse{
		ID: invoice.ID(), Number: invoice.Number(), Status: invoice.Status(), Items: []invoiceItemResponse{},
	})
}

func writeProblem(response http.ResponseWriter, status int, problemType, title string) {
	response.Header().Set("Content-Type", "application/problem+json")
	writeJSON(response, status, map[string]any{"type": problemType, "title": title, "status": status})
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	if response.Header().Get("Content-Type") == "" {
		response.Header().Set("Content-Type", "application/json")
	}
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}
