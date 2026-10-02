package poster

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter() {
	access := chi.Middlewares{
		middleware.RequireAccess(c.log, c.resp, c.srv.AuthService(), acl.Global(), "/poster"),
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
			{Endpoint: "/", Method: http.MethodGet, Handler: c.listPosters, Middlewares: access},
			{Endpoint: "/", Method: http.MethodPost, Handler: c.createPoster, Middlewares: jsonAccess},
			{Endpoint: "/people", Method: http.MethodGet, Handler: c.searchPeople, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodGet, Handler: c.getPoster, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodPatch, Handler: c.updatePoster, Middlewares: jsonAccess},
			{Endpoint: "/{id}/submit", Method: http.MethodPost, Handler: c.submitPoster, Middlewares: access},
			{Endpoint: "/{id}/approve", Method: http.MethodPost, Handler: c.approvePoster, Middlewares: access},
			{Endpoint: "/{id}/reject", Method: http.MethodPost, Handler: c.rejectPoster, Middlewares: jsonAccess},
			{Endpoint: "/{id}/cancel", Method: http.MethodPost, Handler: c.cancelPoster, Middlewares: access},
			{Endpoint: "/{id}/comment", Method: http.MethodGet, Handler: c.listComments, Middlewares: access},
			{Endpoint: "/{id}/comment", Method: http.MethodPost, Handler: c.createComment, Middlewares: jsonAccess},
			{Endpoint: "/{id}/timeline", Method: http.MethodGet, Handler: c.listTimeline, Middlewares: access},
			{Endpoint: "/{id}/version", Method: http.MethodGet, Handler: c.listVersions, Middlewares: access},
			{Endpoint: "/{id}/version/{version}", Method: http.MethodGet, Handler: c.getVersion, Middlewares: access},
			{Endpoint: "/{id}/attachment/presign", Method: http.MethodPost, Handler: c.presignAttachment, Middlewares: jsonAccess},
			{Endpoint: "/{id}/attachment/confirm", Method: http.MethodPost, Handler: c.confirmAttachment, Middlewares: jsonAccess},
			{Endpoint: "/{id}/attachment/{attachmentId}", Method: http.MethodGet, Handler: c.getAttachmentDownload, Middlewares: access},
			{Endpoint: "/{id}/reviewer", Method: http.MethodPost, Handler: c.addReviewers, Middlewares: jsonAccess},
			{Endpoint: "/{id}/reviewer/{userId}", Method: http.MethodDelete, Handler: c.removeReviewer, Middlewares: access},
		},
	}
	c.Router = routes
}
