package handler

import (
	"net/http"
	"time"

	"github.com/vanchaooo/go-marketplace/internal/model"
	"github.com/vanchaooo/go-marketplace/internal/service"
)

type OrderHandler struct {
	orders *service.OrderService
}

func NewOrderHandler(orders *service.OrderService) *OrderHandler {
	return &OrderHandler{orders: orders}
}

type orderItemResponse struct {
	ProductID int64 `json:"product_id"`
	Name string `json:"name"`
	Quantity int64 `json:"quantity"`
	Price int64 `json:"price"`
}

type orderResponse struct {
	ID int64 `json:"id"`
	UserID int64 `json:"user_id"`
	Total int64 `json:"total"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	Items []orderItemResponse `json:"items"`
}

func orderToResponse(order model.Order) orderResponse {
	items := make([]orderItemResponse, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, orderItemResponse{
			ProductID: item.ProductID,
			Name: item.Name,
			Quantity: item.Quantity,
			Price: item.Price,
		})
	}

	return orderResponse{
		ID: order.ID,
		UserID: order.UserID,
		Total: order.Total,
		Status: order.Status,
		CreatedAt: order.CreatedAt,
		Items: items,
	}
}

func (h *OrderHandler) OrderItem(w http.ResponseWriter, r *http.Request) {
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

	order, err := h.orders.OrderItem(r.Context(), userID, productID)
	if err != nil {
		handleServiceErrors(w, err)
		return
	}

	_ = writeJSON(w, http.StatusCreated, orderToResponse(order))
}

func (h *OrderHandler) OrderAllItems(w http.ResponseWriter, r *http.Request) {
	userID, err := parseInt64(r, "user_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID пользователя")
		return
	}

	order, err := h.orders.OrderAllItems(r.Context(), userID)
	if err != nil {
		handleServiceErrors(w, err)
		return
	}

	_ = writeJSON(w, http.StatusCreated, orderToResponse(order))
}

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	userID, err := parseInt64(r, "user_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID пользователя")
		return
	}
	orderID, err := parseInt64(r, "order_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID заказа")
		return
	}

	order, err := h.orders.GetOrder(r.Context(), userID, orderID)
	if err != nil {
		handleServiceErrors(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, orderToResponse(order))
}

func (h *OrderHandler) GetAllOrders(w http.ResponseWriter, r *http.Request) {
	userID, err := parseInt64(r, "user_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID пользователя")
		return
	}

	orders, err := h.orders.GetAllorders(r.Context(), userID)
	if err != nil {
		handleServiceErrors(w, err)
		return
	}

	response := make([]orderResponse, 0, len(orders))
	for _, order := range orders {
		response = append(response, orderToResponse(order))
	}

	_ = writeJSON(w, http.StatusOK, response)
}

func (h *OrderHandler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	userID, err := parseInt64(r, "user_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID пользователя")
		return
	}
	orderID, err := parseInt64(r, "order_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID заказа")
		return
	}

	order, err := h.orders.CancelOrder(r.Context(), userID, orderID)
	if err != nil {
		handleServiceErrors(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, orderToResponse(order))
}