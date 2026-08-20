package http

import (
	"net/http"
	"strconv"

	"github.com/fabioroberto/nfzin/services/inventory/internal/application"
)

type ProductQueryHandler struct {
	list application.ListProducts
	get  application.GetProduct
}

type productPageResponse struct {
	Items    []productResponse `json:"items"`
	Page     int               `json:"page"`
	PageSize int               `json:"pageSize"`
	Total    int64             `json:"total"`
}

func NewProductQueryHandler(list application.ListProducts, get application.GetProduct) ProductQueryHandler {
	return ProductQueryHandler{list: list, get: get}
}

func (handler ProductQueryHandler) Get(response http.ResponseWriter, request *http.Request) {
	productID := request.PathValue("id")
	if !validUUID(productID) {
		writeProblem(response, http.StatusBadRequest, "INVALID_IDENTIFIER", "Identificador inválido", "")
		return
	}
	result, err := handler.get.Execute(request.Context(), productID)
	if err != nil {
		if err == application.ErrProductNotFound {
			writeProblem(response, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Produto não encontrado", "")
			return
		}
		writeProblem(response, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno", "")
		return
	}
	writeJSON(response, http.StatusOK, productResponse{ID: result.ID, Code: result.Code, Description: result.Description, Balance: result.Balance})
}

func (handler ProductQueryHandler) List(response http.ResponseWriter, request *http.Request) {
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

	result, err := handler.list.Execute(request.Context(), page, pageSize)
	if err != nil {
		if err == application.ErrInvalidPagination {
			writeProblem(response, http.StatusBadRequest, "INVALID_PAGINATION", "Paginação inválida", err.Error())
			return
		}
		writeProblem(response, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno", "")
		return
	}

	items := make([]productResponse, len(result.Items))
	for index, item := range result.Items {
		items[index] = productResponse{ID: item.ID, Code: item.Code, Description: item.Description, Balance: item.Balance}
	}
	writeJSON(response, http.StatusOK, productPageResponse{
		Items: items, Page: result.Page, PageSize: result.PageSize, Total: result.Total,
	})
}

func queryInt(request *http.Request, name string, fallback int) (int, error) {
	value := request.URL.Query().Get(name)
	if value == "" {
		return fallback, nil
	}
	return strconv.Atoi(value)
}
