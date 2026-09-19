package auth

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
)

func (c *Controller) verifyEmail(w http.ResponseWriter, r *http.Request) {
	req, err := request.Validate[*models.VerifyEmailRequest](w, r, r.Context(), c.log, c.resp)
	if err != nil {
		return
	}

	if _, err := c.srv.VerifyEmail(r.Context(), *req); err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, verificationError(err))
		return
	}

	c.resp.HTTPSuccess(r, w, http.StatusOK, models.EmailVerificationAcceptedResponse{Status: "verified"})
}
