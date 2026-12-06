package procurement

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter() {
	access := chi.Middlewares{
		middleware.RequireAccess(c.log, c.resp, c.srv.AuthService(), acl.Global(), "/procurement"),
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
			{Endpoint: "/", Method: http.MethodGet, Handler: c.listProcurements, Middlewares: access},
			{Endpoint: "/", Method: http.MethodPost, Handler: c.createProcurement, Middlewares: jsonAccess},
			{Endpoint: "/summary", Method: http.MethodGet, Handler: c.summary, Middlewares: access},
			// Static /bill/* before /{id} so "bill" is not captured as an id.
			{Endpoint: "/bill/{billId}", Method: http.MethodGet, Handler: c.getBill, Middlewares: access},
			{Endpoint: "/bill/{billId}", Method: http.MethodPatch, Handler: c.updateBill, Middlewares: jsonAccess},
			{Endpoint: "/bill/{billId}/timeline", Method: http.MethodGet, Handler: c.listBillTimeline, Middlewares: access},
			{Endpoint: "/bill/{billId}/submit", Method: http.MethodPost, Handler: c.submitBill, Middlewares: jsonAccess},
			{Endpoint: "/bill/{billId}/approve", Method: http.MethodPost, Handler: c.approveBill, Middlewares: access},
			{Endpoint: "/bill/{billId}/reject", Method: http.MethodPost, Handler: c.rejectBill, Middlewares: jsonAccess},
			{Endpoint: "/bill/{billId}/file/presign", Method: http.MethodPost, Handler: c.presignBillFile, Middlewares: jsonAccess},
			{Endpoint: "/bill/{billId}/file/confirm", Method: http.MethodPost, Handler: c.confirmBillFile, Middlewares: jsonAccess},
			{Endpoint: "/bill/{billId}/versions", Method: http.MethodGet, Handler: c.listBillVersions, Middlewares: access},
			{Endpoint: "/bill/{billId}/versions/{version}", Method: http.MethodGet, Handler: c.getBillVersion, Middlewares: access},
			{Endpoint: "/bill/{billId}", Method: http.MethodDelete, Handler: c.deleteBill, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodGet, Handler: c.getProcurement, Middlewares: access},
			{Endpoint: "/{id}", Method: http.MethodPatch, Handler: c.updateProcurement, Middlewares: jsonAccess},
			{Endpoint: "/{id}/submit", Method: http.MethodPost, Handler: c.submitProcurement, Middlewares: jsonAccess},
			{Endpoint: "/{id}/approve", Method: http.MethodPost, Handler: c.approveProcurement, Middlewares: access},
			{Endpoint: "/{id}/reject", Method: http.MethodPost, Handler: c.rejectProcurement, Middlewares: jsonAccess},
			{Endpoint: "/{id}/dispatch", Method: http.MethodPost, Handler: c.dispatchProcurement, Middlewares: jsonAccess},
			{Endpoint: "/{id}/undispatch", Method: http.MethodPost, Handler: c.undispatchProcurement, Middlewares: jsonAccess},
			{Endpoint: "/{id}/cancel", Method: http.MethodPost, Handler: c.cancelProcurement, Middlewares: access},
			{Endpoint: "/{id}/comment", Method: http.MethodGet, Handler: c.listComments, Middlewares: access},
			{Endpoint: "/{id}/comment", Method: http.MethodPost, Handler: c.addComment, Middlewares: jsonAccess},
			{Endpoint: "/{id}/comment/{commentId}", Method: http.MethodDelete, Handler: c.deleteComment, Middlewares: access},
			{Endpoint: "/{id}/timeline", Method: http.MethodGet, Handler: c.listTimeline, Middlewares: access},
			{Endpoint: "/{id}/bills", Method: http.MethodGet, Handler: c.listBills, Middlewares: access},
			{Endpoint: "/{id}/bills/presign", Method: http.MethodPost, Handler: c.presignBill, Middlewares: jsonAccess},
			{Endpoint: "/{id}/bills/confirm", Method: http.MethodPost, Handler: c.confirmBill, Middlewares: jsonAccess},
		},
	}
	c.Router = routes
}
