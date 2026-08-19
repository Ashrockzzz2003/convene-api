package authhttp

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
	"github.com/go-chi/chi/v5"
)

func Router(svc auth.Service, log *logger.Logger) http.Handler {
	r := chi.NewRouter()

	return r
}
