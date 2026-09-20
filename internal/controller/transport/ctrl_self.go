package transport

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/transport"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
)

func (c *Controller) getSelf(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	principal, ok := middleware.RequirePrincipal(w, r, c.resp)
	if !ok {
		return
	}
	resp, err := c.srv.GetSelf(ctx, principal)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	if resp == nil {
		c.resp.HTTPSuccess(r, w, http.StatusOK, map[string]any{"request": nil})
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusOK, map[string]any{"request": resp})
}

func (c *Controller) createSelf(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	principal, ok := middleware.RequirePrincipal(w, r, c.resp)
	if !ok {
		return
	}
	req, err := request.Validate[*models.CreateTransportRequestBody](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}
	resp, err := c.srv.CreateSelf(ctx, principal, *req)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusCreated, resp)
}
