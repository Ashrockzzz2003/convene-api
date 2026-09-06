package statushttp

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter() {
	routes := &router.ServiceRouter{
		Middlewares: chi.Middlewares{
			// Middlwares applicable to all endpoints
		},
		Routes: []router.CommonRouter{
			{
				Endpoint: "/db-health",
				Method:   http.MethodGet,
				Handler:  c.CheckDbStatus,
			},
			{
				Endpoint: "/kv-health",
				Method:   http.MethodGet,
				Handler:  c.CheckKvStatus,
			},
		},
	}

	c.Router = routes
}
