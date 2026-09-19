package auth

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
)

func (c *Controller) resendEmailVerification(w http.ResponseWriter, r *http.Request) {
	var (
		ctx  = r.Context()
		resp models.EmailVerificationAcceptedResponse
	)

	req, err := request.Validate[*models.ResendEmailVerificationRequest](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}

	_, err = c.srv.ResendEmailVerification(r.Context(), *req)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	resp.Status = "verification_requested"

	// TODO: Email delivery has to be added here. The service delivery payload must not leave the HTTP boundary.

	c.resp.HTTPSuccess(r, w, http.StatusAccepted, resp)
}
