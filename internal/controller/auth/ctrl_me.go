package auth

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
)

func (c *Controller) me(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.RequirePrincipal(w, r, c.resp)
	if !ok {
		return
	}

	memberships := principal.Memberships
	if memberships == nil {
		memberships = []models.OrgMembershipDTO{}
	}

	c.resp.HTTPSuccess(r, w, http.StatusOK, models.MeHTTPResponse{
		User: models.LoginUser{
			ID:                      principal.UserID,
			Email:                   principal.Email,
			IsPlatformAdministrator: principal.IsPlatformAdministrator,
			IsGeneralAdmin:          principal.IsGeneralAdmin,
			Memberships:             memberships,
		},
	})
}
