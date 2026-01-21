// Package handler provides HTTP request handlers for the application.
package handler

import (
	"encoding/json"
	"net/http"
)

// SuccessResponse represents a successful API response.
type SuccessResponse struct {
	Data interface{} `json:"data"`
}

// ErrorResponse represents an error API response.
type ErrorResponse struct {
	Errors []ErrorDetail `json:"errors"`
}

// ErrorDetail represents details of an error.
type ErrorDetail struct {
	Message string `json:"message"`
	Help    string `json:"help,omitempty"`
	Phrase  string `json:"phrase,omitempty"`
}

// WriteSuccess writes a successful JSON response.
func WriteSuccess(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := SuccessResponse{Data: data}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		// If JSON encoding fails, we can't do much but log it
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// WriteError writes an error JSON response.
func WriteError(w http.ResponseWriter, statusCode int, message, help, phrase string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := ErrorResponse{
		Errors: []ErrorDetail{
			{
				Message: message,
				Help:    help,
				Phrase:  phrase,
			},
		},
	}

	json.NewEncoder(w).Encode(response)
}
