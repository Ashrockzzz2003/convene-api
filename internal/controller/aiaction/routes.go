package aiaction

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter() {
	access := chi.Middlewares{
		middleware.RequireAccess(c.log, c.resp, c.srv.AuthService(), acl.Global(), "/aiaction"),
	}
	jsonAccess := chi.Middlewares{
		middleware.ContentTypeValidator(c.log, c.resp, "application/json"),
		middleware.RequireAccess(c.log, c.resp, c.srv.AuthService(), acl.Global(), "/aiaction"),
	}
	// Human-only HITL approval endpoints strictly require the browser session
	// cookie and reject Authorization Bearer tokens used by MCP agents.
	cookieOnly := chi.Middlewares{
		middleware.RequireCookieSession(c.log, c.resp, c.srv.AuthService()),
	}

	routes := &router.ServiceRouter{
		Middlewares: chi.Middlewares{
			middleware.RecoverHandler(c.log, c.resp),
			middleware.TraceHandler(c.log),
			middleware.LoggerHandler(c.log),
		},
		Routes: []router.CommonRouter{
			{Endpoint: "/", Method: http.MethodGet, Handler: c.listActions, Middlewares: access},
			{Endpoint: "/propose", Method: http.MethodPost, Handler: c.proposeAction, Middlewares: jsonAccess},
			{Endpoint: "/uploads", Method: http.MethodPost, Handler: c.createUpload, Middlewares: jsonAccess},
			{Endpoint: "/uploads", Method: http.MethodGet, Handler: c.listUploads, Middlewares: access},
			{Endpoint: "/uploads/{id}", Method: http.MethodGet, Handler: c.getUpload, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodGet, Handler: c.getAction, Middlewares: access},
			{Endpoint: "/{id}/approve", Method: http.MethodPost, Handler: c.approveAction, Middlewares: cookieOnly},
			{Endpoint: "/{id}/reject", Method: http.MethodPost, Handler: c.rejectAction, Middlewares: cookieOnly},
			{Endpoint: "/{id}/cancel", Method: http.MethodPost, Handler: c.cancelAction, Middlewares: access},
		},
	}
	c.Router = routes
}
