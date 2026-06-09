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

type CartHandler struct {
	cartService *services.CartService
}

func NewCartHandler(cartService *services.CartService) *CartHandler {
	return &CartHandler{
		cartService: cartService,
	}
}

func (h *CartHandler) AddItemToCart(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		utils.HandleError(w, utils.ErrBadRequest("User ID not found"))
		return
	}

	var req models.AddCartItemRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.HandleError(w, utils.ErrBadRequest("Invalid JSON"))
		return
	}

	if err := h.cartService.AddItemToCart(userID, req); err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusCreated, utils.APIResponse{
		Status:  "success",
		Message: "Item added to cart",
	})
}

func (h *CartHandler) GetCart(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		utils.HandleError(w, utils.ErrBadRequest("User ID not found"))
		return
	}

	cart, err := h.cartService.GetCart(userID)
	if err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusOK, utils.APIResponse{
		Status: "success",
		Data:   cart,
	})
}

func (h *CartHandler) RemoveItemFromCart(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		utils.HandleError(w, utils.ErrBadRequest("User ID not found"))
		return
	}

	itemID, err := strconv.Atoi(mux.Vars(r)["itemId"])
	if err != nil {
		utils.HandleError(w, utils.ErrBadRequest("Invalid cart item ID"))
		return
	}

	if err := h.cartService.RemoveItemFromCart(userID, itemID); err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusOK, utils.APIResponse{
		Status:  "success",
		Message: "Item removed from cart",
	})
}
