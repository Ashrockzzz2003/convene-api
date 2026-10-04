package middleware

import (
	"context"
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/partnerauth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
)

// PartnerAPIKeyHeader carries the shared secret for server-to-server partner calls.
const PartnerAPIKeyHeader = "X-Api-Key"

type partnerPrincipalKey struct{}

// PartnerPrincipal identifies a trusted partner backend (not a user session).
type PartnerPrincipal struct {
	KeyFingerprint string
}

// RequirePartnerKey gates server-to-server routes behind a static API key.
// It never consults sessions or the ACL catalog; the partner backend is trusted
// to have authenticated its own users. Fails closed when no key is configured.
func RequirePartnerKey(log *logger.Logger, resp *response.Response, verifier *partnerauth.Verifier) func(http.Handler) http.Handler {
	log = log.Named(literals.MiddlewareAuth)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !verifier.Configured() {
				resp.HTTPFail(r, w, "partner api keys not configured",
					custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_SERVICE_UNAVAILABLE))
				return
			}
			fingerprint, ok := verifier.Verify(r.Header.Get(PartnerAPIKeyHeader))
			if !ok {
				resp.HTTPFail(r, w, "partner api key authentication failed",
					custerr.NewBasicAppError(custerr.ERR_CODE_API_KEY_INVALID, custerr.ERR_KIND_UNAUTHORIZED))
				return
			}

			ctx := context.WithValue(r.Context(), partnerPrincipalKey{}, PartnerPrincipal{KeyFingerprint: fingerprint})
			ctx = logger.AppendFieldsToContext(ctx,
				logger.String("partner_key", fingerprint),
			)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func PartnerPrincipalFromContext(ctx context.Context) (PartnerPrincipal, bool) {
	p, ok := ctx.Value(partnerPrincipalKey{}).(PartnerPrincipal)
	return p, ok
}
