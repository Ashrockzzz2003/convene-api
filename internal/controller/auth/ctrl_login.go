package auth

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
)

func (c *Controller) login(w http.ResponseWriter, r *http.Request) {
	var (
		ctx  = r.Context()
		resp = models.LoginResponse{}
	)

	req, err := request.Validate[*models.LoginRequest](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}

	// Decide based on which login flow is being used.
	resp, err = c.srv.LoginWithEmailPassword(ctx, *req)
	if err != nil {
		c.log.Error(ctx, "login(LoginWithEmailPassword) errored",
			logger.Err(err),
			logger.Any("request_obj", req),
		)
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}

	c.resp.HTTPSuccess(r, w, http.StatusOK, resp)
}
