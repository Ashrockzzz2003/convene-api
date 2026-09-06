package auth

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter(appID string) *router.ServiceRouter {
	routes := &router.ServiceRouter{
		AppID: appID,
		Middlewares: chi.Middlewares{
			// middlewares applicable to all endpoints
			middleware.RecoverHandler(c.logger),
			middleware.TraceHandler(c.logger),
			middleware.LoggerHandler(c.logger),
			middleware.ContentTypeValidator(c.logger, c.response, "application/json"),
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

	return routes
}
