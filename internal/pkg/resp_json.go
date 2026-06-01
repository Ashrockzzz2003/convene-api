package pkg

import (
	"encoding/json"
	"net/http"
)

type JSONResponse struct {
	Data any `json:"data"`
}

func JSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(JSONResponse{Data: data}); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Error: "INTERNAL_SERVER_ERROR"})
	}
}
