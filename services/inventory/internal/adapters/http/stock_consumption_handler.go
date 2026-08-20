package http

import (
	"errors"
	"net/http"

	"github.com/fabioroberto/nfzin/services/inventory/internal/application"
	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
)

type StockConsumptionHandler struct {
	consume application.ConsumeStock
}

type consumeStockRequest struct {
	InvoiceID string                    `json:"invoiceId"`
	Items     []consumeStockItemRequest `json:"items"`
}

type consumeStockItemRequest struct {
	ProductID string `json:"productId"`
	Quantity  int64  `json:"quantity"`
}

func NewStockConsumptionHandler(consume application.ConsumeStock) StockConsumptionHandler {
	return StockConsumptionHandler{consume: consume}
}

func (handler StockConsumptionHandler) Create(response http.ResponseWriter, request *http.Request) {
	var input consumeStockRequest
	if err := decodeJSONRequest(response, request, &input); err != nil {
		writeJSONRequestError(response, err)
		return
	}
	if !validUUID(input.InvoiceID) {
		writeProblem(response, http.StatusBadRequest, "INVALID_STOCK_CONSUMPTION", "Consumo de estoque inválido", "invalid invoice id")
		return
	}
	for _, item := range input.Items {
		if !validUUID(item.ProductID) {
			writeProblem(response, http.StatusBadRequest, "INVALID_STOCK_CONSUMPTION", "Consumo de estoque inválido", "invalid product id")
			return
		}
	}

	items := make([]application.ConsumeStockItem, len(input.Items))
	for index, item := range input.Items {
		items[index] = application.ConsumeStockItem{ProductID: item.ProductID, Quantity: item.Quantity}
	}
	err := handler.consume.Execute(request.Context(), application.ConsumeStockCommand{
		IdempotencyKey: request.Header.Get("Idempotency-Key"),
		InvoiceID:      input.InvoiceID,
		Items:          items,
	})
	if err != nil {
		handler.writeError(response, err)
		return
	}

	response.WriteHeader(http.StatusNoContent)
}

func (StockConsumptionHandler) writeError(response http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrEmptyStockConsumption),
		errors.Is(err, domain.ErrInvalidIdempotencyKey),
		errors.Is(err, domain.ErrInvalidInvoiceID),
		errors.Is(err, domain.ErrInvalidProductID),
		errors.Is(err, domain.ErrInvalidQuantity),
		errors.Is(err, domain.ErrTooManyStockItems):
		writeProblem(response, http.StatusBadRequest, "INVALID_STOCK_CONSUMPTION", "Consumo de estoque inválido", err.Error())
	case errors.Is(err, domain.ErrInsufficientStock):
		writeProblem(response, http.StatusConflict, "INSUFFICIENT_STOCK", "Estoque insuficiente", err.Error())
	case errors.Is(err, application.ErrIdempotencyConflict):
		writeProblem(response, http.StatusConflict, "IDEMPOTENCY_CONFLICT", "Conflito de idempotência", err.Error())
	case errors.Is(err, application.ErrConsumptionInProcess):
		writeProblem(response, http.StatusConflict, "CONSUMPTION_IN_PROCESS", "Consumo em processamento", err.Error())
	default:
		writeProblem(response, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno", "")
	}
}
