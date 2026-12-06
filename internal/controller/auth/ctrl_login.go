package auth

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/cookieutils"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
)

func (c *Controller) login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	req, err := request.Validate[*models.LoginRequest](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}

	resp, err := c.srv.LoginWithEmailPassword(ctx, *req)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}

	cookieutils.SetSessionCookie(w, resp.Session.Token, resp.Session.ExpiresAt)
	c.resp.HTTPSuccess(r, w, http.StatusOK, models.LoginHTTPResponse{
		User: resp.User,
		Session: models.BrowserSession{
			ID:            resp.Session.ID,
			Identifier:    resp.Session.Identifier,
			Audience:      resp.Session.Audience,
			IdleExpiresAt: resp.Session.IdleExpiresAt,
			ExpiresAt:     resp.Session.ExpiresAt,
		},
	})
}
