package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/vivekverma328/grocery-store-management-system/models"
	"github.com/vivekverma328/grocery-store-management-system/services"
	"github.com/vivekverma328/grocery-store-management-system/utils"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) SignUp(w http.ResponseWriter, r *http.Request) {
	var req models.SignupRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.HandleError(w, utils.ErrBadRequest("Invalid JSON"))
		return
	}

	user, err := h.authService.Signup(req)
	if err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusCreated, utils.APIResponse{
		Status:  "success",
		Message: "signup successful",
		Data:    user,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.HandleError(w, utils.ErrBadRequest("Invalid JSON"))
		return
	}

	loginData, err := h.authService.Login(req)
	if err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusOK, utils.APIResponse{
		Status:  "success",
		Message: "Login successful",
		Data:    loginData,
	})
}
