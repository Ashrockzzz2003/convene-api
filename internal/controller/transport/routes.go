package transport

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter() {
	access := chi.Middlewares{
		middleware.RequireAccess(c.log, c.resp, c.srv.AuthService(), acl.Global(), "/transport"),
	}
	jsonCT := chi.Middlewares{
		middleware.ContentTypeValidator(c.log, c.resp, "application/json"),
	}
	jsonAccess := append(jsonCT, access...)

	routes := &router.ServiceRouter{
		Middlewares: chi.Middlewares{
			middleware.RecoverHandler(c.log, c.resp),
			middleware.TraceHandler(c.log),
			middleware.LoggerHandler(c.log),
		},
		Routes: []router.CommonRouter{
			{Endpoint: "/", Method: http.MethodGet, Handler: c.listRequests, Middlewares: access},
			{Endpoint: "/new", Method: http.MethodPost, Handler: c.createDesk, Middlewares: jsonAccess},
			{Endpoint: "/self", Method: http.MethodGet, Handler: c.getSelf, Middlewares: access},
			{Endpoint: "/self", Method: http.MethodPost, Handler: c.createSelf, Middlewares: jsonAccess},
			{Endpoint: "/self", Method: http.MethodPatch, Handler: c.patchSelf, Middlewares: jsonAccess},
			{Endpoint: "/self/change-request", Method: http.MethodPost, Handler: c.createChangeRequest, Middlewares: jsonAccess},
			{Endpoint: "/self/change-request", Method: http.MethodDelete, Handler: c.deleteChangeRequest, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodGet, Handler: c.getRequest, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodPatch, Handler: c.patchRequest, Middlewares: jsonAccess},
			{Endpoint: "/{id}/allot", Method: http.MethodPost, Handler: c.allotRequest, Middlewares: jsonAccess},
			{Endpoint: "/{id}/notify", Method: http.MethodGet, Handler: c.listNotifications, Middlewares: access},
			{Endpoint: "/{id}/notify", Method: http.MethodPost, Handler: c.createNotification, Middlewares: jsonAccess},
		},
	}
	c.Router = routes
}
