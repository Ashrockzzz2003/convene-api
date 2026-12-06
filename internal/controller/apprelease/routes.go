package apprelease

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter() {
	access := chi.Middlewares{
		middleware.RequireAccess(c.log, c.resp, c.srv.AuthService(), acl.Global(), "/apprelease"),
	}
	jsonAccess := append(chi.Middlewares{
		middleware.ContentTypeValidator(c.log, c.resp, "application/json"),
	}, access...)

	routes := &router.ServiceRouter{
		Middlewares: chi.Middlewares{
			middleware.RecoverHandler(c.log, c.resp),
			middleware.TraceHandler(c.log),
			middleware.LoggerHandler(c.log),
		},
		Routes: []router.CommonRouter{
			{Endpoint: "/check", Method: http.MethodGet, Handler: c.checkUpdate, Middlewares: access},
			{Endpoint: "/", Method: http.MethodPut, Handler: c.upsertRelease, Middlewares: jsonAccess},
		},
	}
	c.Router = routes
}
