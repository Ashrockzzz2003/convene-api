package auth

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
)

func (c *Controller) forgotPassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	req, err := request.Validate[*models.ForgotPasswordRequest](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}
	if err := c.srv.ForgotPassword(ctx, *req); err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusAccepted, models.ForgotPasswordResponse{Status: "reset_requested"})
}
