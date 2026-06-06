package pkg

import (
	"github.com/go-chi/render"
	"net/http"
)

type Validatable interface {
	Validate() error
}

func ValidateRequest[T Validatable](w http.ResponseWriter, r *http.Request) (*T, bool) {
	var req T

	if err := render.DecodeJSON(r.Body, &req); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"message": "The request is malformed",
		})
		return nil, false
	}

	if err := req.Validate(); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"message": "The request has invalid params",
		})
		return nil, false
	}

	return &req, true
}
