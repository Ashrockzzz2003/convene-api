package statushttp

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/status"
	"github.com/go-chi/chi/v5"
)

func Router(svc status.Service, log *logger.Logger) http.Handler {
	r := chi.NewRouter()

	r.Get("/health", CheckHealthStatus(log))
	r.Get("/db", CheckDbStatus(svc, log))
	r.Get("/kv", CheckKvStatus(svc, log))

	return r
}
