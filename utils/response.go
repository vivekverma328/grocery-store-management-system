package utils

import (
	"encoding/json"
	"net/http"
)

type APIResponse struct {
	Status  string      `json:"status"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

func JSON(w http.ResponseWriter, code int, payload APIResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}

func HandleError(w http.ResponseWriter, err error) {
	if appErr, ok := err.(*AppError); ok {
		JSON(w, appErr.Code, APIResponse{
			Status: "error",
			Message: appErr.Message,
		})
		return
	}

	JSON(w, http.StatusInternalServerError, APIResponse{
		Status: "error",
		Message: "Something went wrong",
	})
}
