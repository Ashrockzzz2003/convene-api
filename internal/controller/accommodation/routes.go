package accommodation

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter() {
	access := chi.Middlewares{
		middleware.RequireAccess(c.log, c.resp, c.srv.AuthService(), acl.Global(), "/accommodation"),
	}
	routes := &router.ServiceRouter{
		Middlewares: chi.Middlewares{
			middleware.RecoverHandler(c.log, c.resp),
			middleware.TraceHandler(c.log),
			middleware.LoggerHandler(c.log),
			middleware.ContentTypeValidator(c.log, c.resp, "application/json"),
		},
		Routes: []router.CommonRouter{
			{Endpoint: "/me", Method: http.MethodGet, Handler: c.getMe, Middlewares: access},
			{Endpoint: "/request", Method: http.MethodPost, Handler: c.createRequest, Middlewares: access},
			{Endpoint: "/pool", Method: http.MethodGet, Handler: c.listPools, Middlewares: access},
			{Endpoint: "/pool", Method: http.MethodPost, Handler: c.createPool, Middlewares: access},
			{Endpoint: "/pool/{id}", Method: http.MethodGet, Handler: c.getPool, Middlewares: access},
			{Endpoint: "/pool/{id}", Method: http.MethodPatch, Handler: c.updatePool, Middlewares: access},
			{Endpoint: "/pool/{id}", Method: http.MethodDelete, Handler: c.deletePool, Middlewares: access},
			{Endpoint: "/pool/{id}/rooms", Method: http.MethodGet, Handler: c.listRooms, Middlewares: access},
			{Endpoint: "/pool/{id}/rooms", Method: http.MethodPost, Handler: c.createRoom, Middlewares: access},
			{Endpoint: "/pool/{id}/rooms/{roomId}", Method: http.MethodGet, Handler: c.getRoom, Middlewares: access},
			{Endpoint: "/pool/{id}/rooms/{roomId}", Method: http.MethodPatch, Handler: c.updateRoom, Middlewares: access},
			{Endpoint: "/pool/{id}/rooms/{roomId}", Method: http.MethodDelete, Handler: c.deleteRoom, Middlewares: access},
			{Endpoint: "/pool/{id}/rooms/{roomId}/allot", Method: http.MethodPost, Handler: c.createAllotment, Middlewares: access},
			{Endpoint: "/pool/{id}/rooms/{roomId}/allot/{allotId}", Method: http.MethodPatch, Handler: c.updateAllotment, Middlewares: access},
			{Endpoint: "/pool/{id}/rooms/{roomId}/allot/{allotId}", Method: http.MethodDelete, Handler: c.deleteAllotment, Middlewares: access},
		},
	}
	c.Router = routes
}
