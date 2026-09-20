package statusupdate

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter() {
	access := chi.Middlewares{
		middleware.RequireAccess(c.log, c.resp, c.srv.AuthService(), acl.Global(), "/statusupdate"),
	}
	routes := &router.ServiceRouter{
		Middlewares: chi.Middlewares{
			middleware.RecoverHandler(c.log, c.resp),
			middleware.TraceHandler(c.log),
			middleware.LoggerHandler(c.log),
			middleware.ContentTypeValidator(c.log, c.resp, "application/json"),
		},
		Routes: []router.CommonRouter{
			{Endpoint: "/", Method: http.MethodGet, Handler: c.listUpdates, Middlewares: access},
			{Endpoint: "/", Method: http.MethodPost, Handler: c.createUpdate, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodGet, Handler: c.getUpdate, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodPatch, Handler: c.updateUpdate, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodDelete, Handler: c.deleteUpdate, Middlewares: access},
		},
	}
	c.Router = routes
}
