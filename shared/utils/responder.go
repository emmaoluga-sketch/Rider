package utils

import (
	"encoding/json"
	"net/http"
)

// APIResponse is a uniform response structure for all API responses
type APIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// Respond writes a uniform JSON response with status code
func Respond(w http.ResponseWriter, statusCode int, data interface{}, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := APIResponse{
		Status:  http.StatusText(statusCode),
		Message: message,
		Data:    data,
	}

	json.NewEncoder(w).Encode(response)
}

// RespondError writes an error response
func RespondError(w http.ResponseWriter, statusCode int, errorMsg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := APIResponse{
		Status: http.StatusText(statusCode),
		Error:  errorMsg,
	}

	json.NewEncoder(w).Encode(response)
}

// RespondSuccess writes a success response
func RespondSuccess(w http.ResponseWriter, statusCode int, data interface{}, message string) {
	Respond(w, statusCode, data, message)
}
