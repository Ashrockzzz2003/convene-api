package pkg

import (
	"encoding/json"
	"net/http"
)

type PaginatedResponse struct {
	Data       any `json:"data"`
	Pagination any `json:"pagination,omitempty"`
}

func Paginate(w http.ResponseWriter, statusCode int, data any, meta any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	payload := PaginatedResponse{
		Data:       data,
		Pagination: meta,
	}

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Error: "INTERNAL_SERVER_ERROR"})
	}
}
