package users

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter() {
	access := chi.Middlewares{
		middleware.RequireAccess(c.log, c.resp, c.srv.AuthService(), acl.Global(), "/users"),
	}
	routes := &router.ServiceRouter{
		Middlewares: chi.Middlewares{
			middleware.RecoverHandler(c.log, c.resp),
			middleware.TraceHandler(c.log),
			middleware.LoggerHandler(c.log),
			middleware.ContentTypeValidator(c.log, c.resp, "application/json"),
		},
		Routes: []router.CommonRouter{
			{Endpoint: "/registrations", Method: http.MethodGet, Handler: c.listRegistrations, Middlewares: access},
			{Endpoint: "/registrations/desk", Method: http.MethodPatch, Handler: c.patchDesk, Middlewares: access},
			{Endpoint: "/mentees", Method: http.MethodGet, Handler: c.listMentees, Middlewares: access},
			{Endpoint: "/revenue", Method: http.MethodGet, Handler: c.revenue, Middlewares: access},
			{Endpoint: "/sync", Method: http.MethodPost, Handler: c.syncRegistrations, Middlewares: access},
		},
	}
	c.Router = routes
}
