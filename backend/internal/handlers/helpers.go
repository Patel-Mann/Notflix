package handlers

import (
	"encoding/json"
	"net/http"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func RespondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func RespondWithError(w http.ResponseWriter, status int, message string) {
	RespondJSON(w, status, APIResponse{Success: false, Error: message})
}

func RespondWithSuccess(w http.ResponseWriter, status int, message string, data interface{}) {
	RespondJSON(w, status, APIResponse{Success: true, Message: message, Data: data})
}
