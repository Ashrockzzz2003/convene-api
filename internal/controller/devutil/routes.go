package statushttp

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter() {
	routes := &router.ServiceRouter{
		Middlewares: chi.Middlewares{
			middleware.RecoverHandler(c.log, c.resp),
			middleware.TraceHandler(c.log),
			middleware.LoggerHandler(c.log),
			middleware.ContentTypeValidator(c.log, c.resp, "application/json"),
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
