package poster

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/poster"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) listPosters(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	principal, ok := middleware.RequirePrincipal(w, r, c.resp)
	if !ok {
		return
	}
	query, err := models.ParseListPostersQuery(r.URL.Query())
	if err != nil {
		c.resp.HTTPFail(r, w, err.Error(),
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return
	}
	resp, err := c.srv.List(ctx, principal, query)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusOK, resp)
}

func (c *Controller) createPoster(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	principal, ok := middleware.RequirePrincipal(w, r, c.resp)
	if !ok {
		return
	}
	req, err := request.Validate[*models.CreatePosterRequest](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}
	resp, err := c.srv.Create(ctx, principal, *req)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusCreated, resp)
}

func (c *Controller) getPoster(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	principal, ok := middleware.RequirePrincipal(w, r, c.resp)
	if !ok {
		return
	}
	id, err := models.ParsePosterID(chi.URLParam(r, "id"))
	if err != nil {
		c.resp.HTTPFail(r, w, err.Error(),
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return
	}
	resp, err := c.srv.Get(ctx, principal, id)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusOK, resp)
}

func (c *Controller) updatePoster(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	principal, ok := middleware.RequirePrincipal(w, r, c.resp)
	if !ok {
		return
	}
	id, err := models.ParsePosterID(chi.URLParam(r, "id"))
	if err != nil {
		c.resp.HTTPFail(r, w, err.Error(),
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return
	}
	req, err := request.Validate[*models.UpdatePosterRequest](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}
	resp, err := c.srv.Update(ctx, principal, id, *req)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusOK, resp)
}
