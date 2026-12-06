package auth

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
)

func (c *Controller) logout(w http.ResponseWriter, r *http.Request) {
	var (
		ctx  = r.Context()
		resp = models.LogoutResponse{}
	)

	req, err := request.Validate[*models.LogoutRequest](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}

	// Decide whether to logout for one device or all devices based on request
	resp, err = c.srv.Logout(ctx, *req)
	if err != nil {
		c.log.Error(ctx, "logout(Logout) errored",
			logger.Err(err),
			logger.Any("request_obj", req),
		)
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}

	c.resp.HTTPSuccess(r, w, http.StatusOK, resp)
}
