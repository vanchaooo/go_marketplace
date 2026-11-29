package handler

import (
	"net/http"
	"github.com/vanchaooo/go-marketplace/internal/model"
	"github.com/vanchaooo/go-marketplace/internal/service"
)

type ProductHandler struct {
	products *service.ProductService
}

func NewProductHandler(products *service.ProductService) *ProductHandler {
	return &ProductHandler{products: products}
}

type createProductRequest struct {
	Name string `json:"name"`
	Price int64 `json:"price"`
	Stock int64 `json:"stock"`
}

type updateProductRequest struct {
	Name string `json:"name"`
	Price int64 `json:"price"`
	Stock int64 `json:"stock"`
}

type productResponse struct {
	ID int64 `json:"id"`
	Name string `json:"name"`
	Price int64 `json:"price"`
	Stock int64 `json:"stock"`
}

func productToResponse(product model.Product) productResponse {
	return productResponse{
		ID: product.ID,
		Name: product.Name,
		Price: product.Price,
		Stock: product.Stock,
	}
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var request createProductRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}

	product, err := h.products.AddNewProduct(r.Context(), request.Name, request.Price, request.Stock)
	if err != nil{
		handleServiceErrors(w, err)
		return
	}

	_ = writeJSON(w, http.StatusCreated, productToResponse(product))
}

func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64(r, "product_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID")
		return
	}

	var request updateProductRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}

	product, err := h.products.UpdateProduct(r.Context(), id, request.Name, request.Price, request.Stock)
	if err != nil {
		handleServiceErrors(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, productToResponse(product))
}

func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64(r, "product_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID")
		return
	}

	if err := h.products.DeleteProduct(r.Context(), id); err != nil {
		handleServiceErrors(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	productID, err := parseInt64(r, "product_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID")
		return
	}

	product, err := h.products.GetProduct(r.Context(), productID)
	if err != nil {
		handleServiceErrors(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, productToResponse(product))
}

func (h *ProductHandler) GetAllProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.products.GetAllProducts(r.Context())
	if err != nil {
		handleServiceErrors(w, err)
		return
	}

	response := make([]productResponse, 0, len(products))
	for _, product := range products {
		response = append(response, productToResponse(product))
	}

	_ = writeJSON(w, http.StatusOK, response)
}