package event

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter() {
	access := chi.Middlewares{
		middleware.RequireAccess(c.log, c.resp, c.srv.AuthService(), acl.Global(), "/event"),
	}
	routes := &router.ServiceRouter{
		Middlewares: chi.Middlewares{
			middleware.RecoverHandler(c.log, c.resp),
			middleware.TraceHandler(c.log),
			middleware.LoggerHandler(c.log),
			middleware.ContentTypeValidator(c.log, c.resp, "application/json"),
		},
		Routes: []router.CommonRouter{
			{Endpoint: "/", Method: http.MethodGet, Handler: c.listEvents, Middlewares: access},
			{Endpoint: "/", Method: http.MethodPost, Handler: c.createEvent, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodGet, Handler: c.getEvent, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodPatch, Handler: c.updateEvent, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodDelete, Handler: c.deleteEvent, Middlewares: access},
			{Endpoint: "/{id}/speaker", Method: http.MethodGet, Handler: c.listSpeakers, Middlewares: access},
			{Endpoint: "/{id}/speaker", Method: http.MethodPost, Handler: c.createSpeaker, Middlewares: access},
			{Endpoint: "/{id}/speaker/{speakerId}", Method: http.MethodPatch, Handler: c.updateSpeaker, Middlewares: access},
			{Endpoint: "/{id}/speaker/{speakerId}", Method: http.MethodDelete, Handler: c.deleteSpeaker, Middlewares: access},
			{Endpoint: "/{id}/registration", Method: http.MethodGet, Handler: c.listRegistrations, Middlewares: access},
			{Endpoint: "/{id}/registration", Method: http.MethodPost, Handler: c.createRegistration, Middlewares: access},
			{Endpoint: "/{id}/entry", Method: http.MethodGet, Handler: c.listEntries, Middlewares: access},
			{Endpoint: "/{id}/entry", Method: http.MethodPost, Handler: c.createEntries, Middlewares: access},
			{Endpoint: "/{id}/entry/{entryId}", Method: http.MethodPatch, Handler: c.updateEntry, Middlewares: access},
			{Endpoint: "/{id}/entry/{entryId}", Method: http.MethodDelete, Handler: c.deleteEntry, Middlewares: access},
		},
	}
	c.Router = routes
}
