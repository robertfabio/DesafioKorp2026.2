package http

import (
	"errors"
	"net/http"
	"time"

	"github.com/fabioroberto/nfzin/services/inventory/internal/application"
)

type StockMovementQueryHandler struct {
	list application.ListStockMovements
}

type stockMovementResponse struct {
	ID           string  `json:"id"`
	ProductID    string  `json:"productId"`
	Type         string  `json:"type"`
	Direction    string  `json:"direction"`
	Quantity     int64   `json:"quantity"`
	Delta        int64   `json:"delta"`
	BalanceAfter int64   `json:"balanceAfter"`
	ReferenceID  *string `json:"referenceId"`
	OccurredAt   string  `json:"occurredAt"`
}

type stockMovementPageResponse struct {
	Items    []stockMovementResponse `json:"items"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"pageSize"`
	Total    int64                   `json:"total"`
}

func NewStockMovementQueryHandler(list application.ListStockMovements) StockMovementQueryHandler {
	return StockMovementQueryHandler{list: list}
}

func (handler StockMovementQueryHandler) List(response http.ResponseWriter, request *http.Request) {
	productID := request.PathValue("id")
	if !validUUID(productID) {
		writeProblem(response, http.StatusBadRequest, "INVALID_IDENTIFIER", "Identificador inválido", "")
		return
	}
	page, err := queryInt(request, "page", 1)
	if err != nil {
		writeProblem(response, http.StatusBadRequest, "INVALID_PAGINATION", "Paginação inválida", err.Error())
		return
	}
	pageSize, err := queryInt(request, "pageSize", 20)
	if err != nil {
		writeProblem(response, http.StatusBadRequest, "INVALID_PAGINATION", "Paginação inválida", err.Error())
		return
	}

	result, err := handler.list.Execute(request.Context(), productID, page, pageSize)
	if err != nil {
		switch {
		case errors.Is(err, application.ErrProductNotFound):
			writeProblem(response, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Produto não encontrado", "")
		case errors.Is(err, application.ErrInvalidPagination):
			writeProblem(response, http.StatusBadRequest, "INVALID_PAGINATION", "Paginação inválida", err.Error())
		default:
			writeProblem(response, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno", "")
		}
		return
	}

	items := make([]stockMovementResponse, len(result.Items))
	for index, item := range result.Items {
		items[index] = stockMovementResponse{
			ID: item.ID, ProductID: item.ProductID, Type: string(item.Type), Direction: string(item.Direction),
			Quantity: item.Quantity, Delta: item.Delta, BalanceAfter: item.BalanceAfter,
			ReferenceID: item.ReferenceID, OccurredAt: item.OccurredAt.UTC().Format(time.RFC3339Nano),
		}
	}
	writeJSON(response, http.StatusOK, stockMovementPageResponse{
		Items: items, Page: result.Page, PageSize: result.PageSize, Total: result.Total,
	})
}
