package middleware

import (
	"context"
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/cookieutils"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
)

type authenticatedPrincipalKey struct{}

func RequireSession(log *logger.Logger, resp *response.Response, service auth.Service) func(http.Handler) http.Handler {
	log = log.Named(literals.MiddlewareAuth)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			unauthorized := custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_UNAUTHORIZED)

			cookie, err := r.Cookie(cookieutils.SessionCookieName)
			if err != nil || cookie.Value == "" {
				resp.HTTPFail(r, w, "session authentication failed", unauthorized)
				return
			}

			principal, err := service.ValidateSession(r.Context(), cookie.Value)
			if err != nil {
				// ValidateSession already maps missing/invalid sessions to UNAUTHORIZED.
				resp.HTTPFail(r, w, "session authentication failed", err)
				return
			}

			ctx := context.WithValue(r.Context(), authenticatedPrincipalKey{}, principal)
			ctx = logger.AppendFieldsToContext(ctx,
				logger.String("user_id", principal.UserID.String()),
				logger.String("session_id", principal.SessionID.String()),
			)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func PrincipalFromContext(ctx context.Context) (models.AuthenticatedPrincipal, bool) {
	principal, ok := ctx.Value(authenticatedPrincipalKey{}).(models.AuthenticatedPrincipal)
	return principal, ok
}
