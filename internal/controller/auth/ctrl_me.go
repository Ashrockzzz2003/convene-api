package auth

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
)

func (c *Controller) me(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		c.resp.HTTPFail(
			r,
			w,
			literals.FailedToProcessReq,
			custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_UNAUTHORIZED),
		)
		return
	}

	c.resp.HTTPSuccess(r, w, http.StatusOK, models.MeHTTPResponse{
		User: models.LoginUser{
			ID:                      principal.UserID,
			Email:                   principal.Email,
			IsPlatformAdministrator: principal.IsPlatformAdministrator,
		},
	})
}
