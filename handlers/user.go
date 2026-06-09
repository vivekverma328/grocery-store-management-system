package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/vivekverma328/grocery-store-management-system/models"
	"github.com/vivekverma328/grocery-store-management-system/services"
	"github.com/vivekverma328/grocery-store-management-system/utils"

	"github.com/gorilla/mux"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		utils.HandleError(w, utils.ErrBadRequest("Invalid JSON"))
		return
	}

	if err := h.userService.CreateUser(&user); err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusCreated, utils.APIResponse{
		Status: "success",
		Data:   user,
	})
}

func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.userService.GetUsers()
	if err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusOK, utils.APIResponse{
		Status: "success",
		Data:   users,
	})
}

func (h *UserHandler) GetUserById(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		utils.HandleError(w, utils.ErrBadRequest("Invalid user ID"))
		return
	}

	user, err := h.userService.GetUserById(id)
	if err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusOK, utils.APIResponse{
		Status: "success",
		Data:   user,
	})
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		utils.HandleError(w, utils.ErrBadRequest("Invalid user ID"))
		return
	}

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		utils.HandleError(w, utils.ErrBadRequest("Invalid JSON"))
		return
	}

	updatedUser, err := h.userService.UpdateUser(id, user)
	if err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusOK, utils.APIResponse{
		Status: "success",
		Data:   updatedUser,
	})
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		utils.HandleError(w, utils.ErrBadRequest("Invalid user ID"))
		return
	}

	if err := h.userService.DeleteUser(id); err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusOK, utils.APIResponse{
		Status:  "success",
		Message: "User deleted successfully",
	})
}
