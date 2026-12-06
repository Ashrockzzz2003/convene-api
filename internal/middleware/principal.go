package middleware

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
)

// RequirePrincipal loads the session principal placed by RequireSession /
// RequireAccess. On failure it writes an unauthorized response and returns false.
func RequirePrincipal(
	w http.ResponseWriter,
	r *http.Request,
	resp *response.Response,
) (models.AuthenticatedPrincipal, bool) {
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		resp.HTTPFail(
			r,
			w,
			literals.FailedToProcessReq,
			custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_UNAUTHORIZED),
		)
		return models.AuthenticatedPrincipal{}, false
	}
	return principal, true
}
