package staffallotment

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter() {
	access := chi.Middlewares{
		middleware.RequireAccess(c.log, c.resp, c.srv.AuthService(), acl.Global(), "/staffallotment"),
	}
	routes := &router.ServiceRouter{
		Middlewares: chi.Middlewares{
			middleware.RecoverHandler(c.log, c.resp),
			middleware.TraceHandler(c.log),
			middleware.LoggerHandler(c.log),
			middleware.ContentTypeValidator(c.log, c.resp, "application/json"),
		},
		Routes: []router.CommonRouter{
			{Endpoint: "/", Method: http.MethodGet, Handler: c.listAllotments, Middlewares: access},
			{Endpoint: "/", Method: http.MethodPost, Handler: c.createAllotment, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodGet, Handler: c.getAllotment, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodPatch, Handler: c.updateAllotment, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodDelete, Handler: c.deleteAllotment, Middlewares: access},
		},
	}
	c.Router = routes
}
