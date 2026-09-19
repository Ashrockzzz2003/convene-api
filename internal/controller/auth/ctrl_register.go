package auth

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
)

func (c *Controller) register(w http.ResponseWriter, r *http.Request) {
	var (
		ctx  = r.Context()
		resp models.RegistrationAcceptedResponse
	)

	req, err := request.Validate[*models.RegisterRequest](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}

	if _, err := c.srv.Register(ctx, *req); err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, registrationError(err))
		return
	}
	resp.Status = "verification_required"

	// TODO: Email delivery has to be added here. The service delivery payload must not leave the HTTP boundary.

	c.resp.HTTPSuccess(r, w, http.StatusAccepted, resp)
}
