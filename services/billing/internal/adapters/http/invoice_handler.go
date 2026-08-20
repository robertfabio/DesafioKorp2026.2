package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/fabioroberto/nfzin/services/billing/internal/application"
	"github.com/fabioroberto/nfzin/services/billing/internal/domain"
)

type InvoiceHandler struct {
	create application.CreateInvoice
	add    application.AddInvoiceItem
	close  application.CloseInvoice
}

type addInvoiceItemRequest struct {
	ProductID string `json:"productId"`
	Quantity  int64  `json:"quantity"`
}

type invoiceResponse struct {
	ID               string                         `json:"id"`
	Number           int64                          `json:"number"`
	Status           domain.InvoiceStatus           `json:"status"`
	ProcessingStatus domain.InvoiceProcessingStatus `json:"processingStatus"`
	Items            []invoiceItemResponse          `json:"items"`
}

type invoiceItemResponse struct {
	ProductID   string `json:"productId"`
	ProductCode string `json:"productCode"`
	Description string `json:"description"`
	Quantity    int64  `json:"quantity"`
}

func NewInvoiceHandler(create application.CreateInvoice, add application.AddInvoiceItem, closeInvoice application.CloseInvoice) InvoiceHandler {
	return InvoiceHandler{create: create, add: add, close: closeInvoice}
}

func (handler InvoiceHandler) AddItem(response http.ResponseWriter, request *http.Request) {
	invoiceID := request.PathValue("id")
	if !validUUID(invoiceID) {
		writeProblem(response, http.StatusBadRequest, "INVALID_IDENTIFIER", "Identificador inválido")
		return
	}
	var input addInvoiceItemRequest
	decoder := json.NewDecoder(http.MaxBytesReader(response, request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeProblem(response, http.StatusBadRequest, "INVALID_REQUEST", "Requisição inválida")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeProblem(response, http.StatusBadRequest, "INVALID_REQUEST", "Requisição inválida")
		return
	}
	invoice, err := handler.add.Execute(request.Context(), application.AddInvoiceItemCommand{InvoiceID: invoiceID, ProductID: input.ProductID, Quantity: input.Quantity})
	if err != nil {
		switch {
		case errors.Is(err, application.ErrInvoiceNotFound):
			writeProblem(response, http.StatusNotFound, "INVOICE_NOT_FOUND", "Nota não encontrada")
		case errors.Is(err, application.ErrProductNotFound):
			writeProblem(response, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Produto não encontrado")
		case errors.Is(err, application.ErrProductCatalogUnavailable):
			writeProblem(response, http.StatusBadGateway, "INVENTORY_UNAVAILABLE", "Estoque indisponível")
		case errors.Is(err, domain.ErrInvoiceNotOpen), errors.Is(err, domain.ErrInvoiceItemsLocked), errors.Is(err, domain.ErrDuplicateInvoiceItem):
			writeProblem(response, http.StatusConflict, "INVOICE_ITEM_CONFLICT", "Item não permitido")
		case errors.Is(err, domain.ErrInvalidItemQuantity), errors.Is(err, domain.ErrInvalidInvoiceItem):
			writeProblem(response, http.StatusBadRequest, "INVALID_INVOICE_ITEM", "Item inválido")
		default:
			writeProblem(response, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno")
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
	return invoiceResponse{
		ID: invoice.ID(), Number: invoice.Number(), Status: invoice.Status(),
		ProcessingStatus: invoice.ProcessingStatus(), Items: items,
	}
}

func (handler InvoiceHandler) Create(response http.ResponseWriter, request *http.Request) {
	invoice, err := handler.create.Execute(request.Context())
	if err != nil {
		writeProblem(response, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno")
		return
	}
	writeJSON(response, http.StatusCreated, toInvoiceResponse(invoice))
}

func (handler InvoiceHandler) Close(response http.ResponseWriter, request *http.Request) {
	invoiceID := request.PathValue("id")
	if !validUUID(invoiceID) {
		writeProblem(response, http.StatusBadRequest, "INVALID_IDENTIFIER", "Identificador inválido")
		return
	}
	invoice, err := handler.close.Execute(request.Context(), invoiceID)
	if err != nil {
		switch {
		case errors.Is(err, application.ErrInvoiceNotFound):
			writeProblem(response, http.StatusNotFound, "INVOICE_NOT_FOUND", "Nota não encontrada")
		case errors.Is(err, domain.ErrInvoiceHasNoItems):
			writeProblem(response, http.StatusConflict, "INVOICE_HAS_NO_ITEMS", "A nota precisa de ao menos um item")
		case errors.Is(err, domain.ErrInvoiceNotOpen), errors.Is(err, domain.ErrInvoiceNotClosing), errors.Is(err, domain.ErrInvalidInvoiceState):
			writeProblem(response, http.StatusConflict, "INVOICE_STATE_CONFLICT", "Estado da nota não permite fechamento")
		case errors.Is(err, application.ErrInsufficientStock):
			writeProblem(response, http.StatusConflict, "INSUFFICIENT_STOCK", "Estoque insuficiente")
		case errors.Is(err, application.ErrStockConsumptionInProcess):
			writeRetryableProblem(response, http.StatusConflict, "STOCK_CONSUMPTION_IN_PROCESS", "Baixa de estoque em processamento", true)
		case errors.Is(err, application.ErrStockConsumptionConflict):
			writeProblem(response, http.StatusConflict, "STOCK_CONSUMPTION_CONFLICT", "Conflito na baixa de estoque")
		case errors.Is(err, application.ErrInventoryUnavailable):
			writeRetryableProblem(response, http.StatusServiceUnavailable, "INVENTORY_UNAVAILABLE", "Estoque temporariamente indisponível", true)
		default:
			writeProblem(response, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno")
		}
		return
	}
	writeJSON(response, http.StatusOK, toInvoiceResponse(invoice))
}

func writeProblem(response http.ResponseWriter, status int, problemType, title string) {
	writeRetryableProblem(response, status, problemType, title, false)
}

func writeRetryableProblem(response http.ResponseWriter, status int, problemType, title string, retryable bool) {
	response.Header().Set("Content-Type", "application/problem+json")
	writeJSON(response, status, map[string]any{"type": problemType, "title": title, "status": status, "retryable": retryable})
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	if response.Header().Get("Content-Type") == "" {
		response.Header().Set("Content-Type", "application/json")
	}
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}
