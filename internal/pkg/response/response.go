package response

import (
	"encoding/json"
	"net/http"
)

type H map[string]any

type jsonResponse struct {
	Message    string `json:"message,omitempty"`
	Data       any    `json:"data,omitempty"`
	Error      any    `json:"error,omitempty"`
	Pagination any    `json:"pagination,omitempty"`
}

func WithJSON(w http.ResponseWriter, statusCode int, msg string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	payload := jsonResponse{
		Message: msg,
		Data:    data,
	}

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(jsonResponse{Error: "INTERNAL_SERVER_ERROR"})
	}
}

func WithAbortStatus(w http.ResponseWriter, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
}

func WithAbortJSON(w http.ResponseWriter, statusCode int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	payload := jsonResponse{
		Message: msg,
	}

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(jsonResponse{Error: "INTERNAL_SERVER_ERROR"})
	}
}

func WithPaginatedJSON(w http.ResponseWriter, statusCode int, msg string, data, meta any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	payload := jsonResponse{
		Data:       data,
		Pagination: meta,
	}

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(jsonResponse{Error: "INTERNAL_SERVER_ERROR"})
	}
}

func NotImplemented(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
}
