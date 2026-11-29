package handler

import (
	"net/http"

	"github.com/vanchaooo/go-marketplace/internal/model"
	"github.com/vanchaooo/go-marketplace/internal/service"
)

type CartHandler struct {
	cart *service.CartService
}

func NewCartHandler(cart *service.CartService) *CartHandler {
	return &CartHandler{cart: cart}
}

type addItemRequest struct {
	ProductID int64 `json:"product_id"`
	Quantity int64 `json:"quantity"`
}

type changeQuantityRequest struct {
	Quantity int64 `json:"quantity"`
}

type addItemResponse struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

type cartItemResponse struct {
	ProductID int64 `json:"product_id"`
	Name string `json:"name"`
	Price int64 `json:"price"`
	Quantity int64 `json:"quantity"`
}

type cartResponse struct {
	UserID int64 `json:"user_id"`
	Items []cartItemResponse `json:"items"`
}

func cartItemToResponse(item model.CartItem) cartItemResponse {
	return cartItemResponse{
		ProductID: item.ProductID,
		Name: item.Name,
		Price: item.Price,
		Quantity: item.Quantity,
	}
}

func cartToResponse(cart model.Cart) cartResponse {
	items := make([]cartItemResponse, 0, len(cart.Items))
	for _, item := range cart.Items {
		items = append(items, cartItemToResponse(item))
	}
	return cartResponse{UserID: cart.UserID, Items: items}
}

func (h *CartHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	userID, err := parseInt64(r, "user_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID")
		return
	}

	var request addItemRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}

	item, err := h.cart.AddToCart(r.Context(), userID, request.ProductID, request.Quantity)
	if err != nil {
		handleServiceErrors(w, err)
		return
	}
	_ = writeJSON(w, http.StatusCreated, addItemResponse{
		ProductID: item.ProductID,
		Quantity:  item.Quantity,
	})
}

func (h *CartHandler) ChangeQuantity(w http.ResponseWriter, r *http.Request) {
	userID, err := parseInt64(r, "user_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID пользователя")
		return
	}
	productID, err := parseInt64(r, "product_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID товара")
		return
	}

	var request changeQuantityRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}

	item, err := h.cart.ChangeQuantity(r.Context(), userID, productID, request.Quantity)
	if err != nil {
		handleServiceErrors(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, cartItemToResponse(item))
}

func (h *CartHandler) GetCart(w http.ResponseWriter, r *http.Request) {
	userID, err := parseInt64(r, "user_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID пользователя")
		return
	}
	
	cart, err := h.cart.GetCart(r.Context(), userID)
	if err != nil {
		handleServiceErrors(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, cartToResponse(cart))
}

func (h *CartHandler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	userID, err := parseInt64(r, "user_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID пользователя")
		return
	}
	productID, err := parseInt64(r, "product_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID товара")
		return
	}

	if err := h.cart.DeleteItem(r.Context(), userID, productID); err != nil {
		handleServiceErrors(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}