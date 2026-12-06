package auth

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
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
				Endpoint: "/register",
				Method:   http.MethodPost,
				Handler:  c.register,
			},
			{
				Endpoint: "/email-verification/resend",
				Method:   http.MethodPost,
				Handler:  c.resendEmailVerification,
			},
			{
				Endpoint: "/email-verification/consume",
				Method:   http.MethodPost,
				Handler:  c.verifyEmail,
			},
			{
				Endpoint: "/forgot-password",
				Method:   http.MethodPost,
				Handler:  c.forgotPassword,
			},
			{
				Endpoint: "/reset-password",
				Method:   http.MethodPost,
				Handler:  c.resetPassword,
			},
			{
				Endpoint: "/login",
				Method:   http.MethodPost,
				Handler:  c.login,
			},
			{
				Endpoint: "/me",
				Method:   http.MethodGet,
				Handler:  c.me,
				Middlewares: chi.Middlewares{
					middleware.RequireAccess(c.log, c.resp, c.srv, acl.Global(), "/auth"),
				},
			},
		},
	}

	c.Router = routes
}
