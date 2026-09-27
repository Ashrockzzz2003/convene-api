package apprelease

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/apprelease"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
)

func (c *Controller) upsertRelease(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	principal, ok := middleware.RequirePrincipal(w, r, c.resp)
	if !ok {
		return
	}
	req, err := request.Validate[*models.UpsertAppReleaseRequest](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}
	resp, err := c.srv.Upsert(ctx, principal, *req)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusOK, resp)
}
