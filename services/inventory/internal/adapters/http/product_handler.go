package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/fabioroberto/nfzin/services/inventory/internal/application"
	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
)

type ProductHandler struct {
	create application.CreateProduct
}

type createProductRequest struct {
	Code           string `json:"code"`
	Description    string `json:"description"`
	InitialBalance int64  `json:"initialBalance"`
}

type productResponse struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Description string `json:"description"`
	Balance     int64  `json:"balance"`
}

type problemResponse struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail,omitempty"`
}

func NewProductHandler(create application.CreateProduct) ProductHandler {
	return ProductHandler{create: create}
}

func (handler ProductHandler) Create(response http.ResponseWriter, request *http.Request) {
	var input createProductRequest
	decoder := json.NewDecoder(http.MaxBytesReader(response, request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeProblem(response, http.StatusBadRequest, "INVALID_REQUEST", "Requisição inválida", err.Error())
		return
	}

	product, err := handler.create.Execute(request.Context(), application.CreateProductCommand{
		Code:           input.Code,
		Description:    input.Description,
		InitialBalance: input.InitialBalance,
	})
	if err != nil {
		handler.writeError(response, err)
		return
	}

	writeJSON(response, http.StatusCreated, productResponse{
		ID: product.ID(), Code: product.Code(), Description: product.Description(), Balance: product.Balance(),
	})
}

func (ProductHandler) writeError(response http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidProductCode),
		errors.Is(err, domain.ErrInvalidProductDescription),
		errors.Is(err, domain.ErrInvalidProductBalance):
		writeProblem(response, http.StatusBadRequest, "INVALID_PRODUCT", "Produto inválido", err.Error())
	case errors.Is(err, application.ErrProductCodeConflict):
		writeProblem(response, http.StatusConflict, "PRODUCT_CODE_CONFLICT", "Código já utilizado", err.Error())
	default:
		writeProblem(response, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno", "")
	}
}

func writeProblem(response http.ResponseWriter, status int, problemType, title, detail string) {
	response.Header().Set("Content-Type", "application/problem+json")
	writeJSON(response, status, problemResponse{Type: problemType, Title: title, Status: status, Detail: detail})
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	if response.Header().Get("Content-Type") == "" {
		response.Header().Set("Content-Type", "application/json")
	}
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}
