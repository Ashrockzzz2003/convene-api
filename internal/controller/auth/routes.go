package auth

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter() {
	routes := &router.ServiceRouter{
		Middlewares: chi.Middlewares{
			// middlewares applicable to all endpoints
			middleware.RecoverHandler(c.log, c.resp),
			middleware.TraceHandler(c.log),
			middleware.LoggerHandler(c.log),
			middleware.ContentTypeValidator(c.log, c.resp, "application/json"),
		},
		Routes: []router.CommonRouter{
			{
				Endpoint: "/login",
				Method:   http.MethodPost,
				Handler:  c.login,
				// Middlewares: c.setMiddleware(),
			},
			{
				Endpoint: "/logout",
				Method:   http.MethodPost,
				Handler:  c.logout,
				// Middlewares: c.setMiddleware(),
			},
		},
	}

	c.Router = routes
}
