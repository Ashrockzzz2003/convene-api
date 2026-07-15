package route

import (
	"github.com/IAmRiteshKoushik/convene-platform/internal/api/status"
	"github.com/go-chi/chi/v5"
)

func statusRouter(r chi.Router) {
	r.Get("/db", status.CheckDbStatus)
	r.Get("/cache", status.CheckCacheStatus)
	r.Get("/storage", status.CheckStorageStatus)
}
