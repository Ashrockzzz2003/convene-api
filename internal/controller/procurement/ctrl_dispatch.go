package procurement

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) dispatchProcurement(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	principal, ok := middleware.RequirePrincipal(w, r, c.resp)
	if !ok {
		return
	}
	id, err := models.ParseProcurementID(chi.URLParam(r, "id"))
	if err != nil {
		c.resp.HTTPFail(r, w, err.Error(),
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return
	}
	req, err := request.Validate[*models.DispatchRequest](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}
	resp, err := c.srv.Dispatch(ctx, principal, id, *req)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusOK, resp)
}

func (c *Controller) undispatchProcurement(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	principal, ok := middleware.RequirePrincipal(w, r, c.resp)
	if !ok {
		return
	}
	id, err := models.ParseProcurementID(chi.URLParam(r, "id"))
	if err != nil {
		c.resp.HTTPFail(r, w, err.Error(),
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return
	}
	req, err := request.Validate[*models.DispatchRequest](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}
	resp, err := c.srv.Undispatch(ctx, principal, id, *req)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusOK, resp)
}
