package aiaction

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/aiaction"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
)

func (c *Controller) proposeAction(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	principal, ok := middleware.RequirePrincipal(w, r, c.resp)
	if !ok {
		return
	}
	req, err := request.Validate[*models.ProposeRequest](w, r, ctx, c.log, c.resp)
	if err != nil || req == nil || *req == nil {
		return
	}
	resp, err := c.srv.Propose(ctx, principal, **req, r.Header.Get("X-Convene-Context-Link"))
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusCreated, resp)
}
