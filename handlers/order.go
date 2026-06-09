package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/vivekverma328/grocery-store-management-system/middleware"
	"github.com/vivekverma328/grocery-store-management-system/models"
	"github.com/vivekverma328/grocery-store-management-system/services"
	"github.com/vivekverma328/grocery-store-management-system/utils"

	"github.com/gorilla/mux"
)

type OrderHandler struct {
	orderService *services.OrderService
}

func NewOrderHandler(orderService *services.OrderService) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
	}
}

func (h *OrderHandler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		utils.HandleError(w, utils.ErrBadRequest("User ID not found"))
		return
	}

	order, err := h.orderService.PlaceOrder(userID)
	if err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusCreated, utils.APIResponse{
		Status:  "success",
		Message: "Order placed successfully",
		Data:    order,
	})
}

func (h *OrderHandler) GetMyOrders(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		utils.HandleError(w, utils.ErrBadRequest("User ID not found"))
		return
	}

	orders, err := h.orderService.GetOrdersByUserID(userID)
	if err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusOK, utils.APIResponse{
		Status: "success",
		Data:   orders,
	})
}

func (h *OrderHandler) GetAllOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orderService.GetAllOrders()
	if err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusOK, utils.APIResponse{
		Status: "success",
		Data:   orders,
	})
}

func (h *OrderHandler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	orderID, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		utils.HandleError(w, utils.ErrBadRequest("Invalid order ID"))
		return
	}

	var req models.UpdateOrderStatusRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.HandleError(w, utils.ErrBadRequest("Invalid JSON"))
		return
	}

	order, err := h.orderService.UpdateOrderStatus(orderID, req)
	if err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusOK, utils.APIResponse{
		Status:  "success",
		Message: "Order status updated successfully",
		Data:    order,
	})
}
