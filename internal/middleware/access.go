package middleware

import (
	"net/http"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
)

// RequireAccess applies the ACL route class for the request path.
// serviceMount is the mounted path under /api/v1 (e.g. "/auth") so nested
// routers that only see "/me" still match "/auth/me" in routes.yaml.
// public rules skip session; authenticated/self/permission require a session.
// Org-scoped permission grants are still checked in the service after the
// resource org is known — this middleware only enforces session presence.
func RequireAccess(
	log *logger.Logger,
	resp *response.Response,
	service auth.Service,
	catalog *acl.Catalog,
	serviceMount string,
) func(http.Handler) http.Handler {
	log = log.Named(literals.MiddlewareAuth)
	unauthorized := custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_UNAUTHORIZED)
	forbidden := custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	serviceMount = "/" + strings.Trim(serviceMount, "/")

	return func(next http.Handler) http.Handler {
		sessionGate := RequireSession(log, resp, service)

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if catalog == nil {
				resp.HTTPFail(r, w, "acl catalog not loaded", forbidden)
				return
			}

			aclPath := ComposeACLPath(serviceMount, r.URL.Path)
			rule, ok := catalog.Match(r.Method, aclPath)
			if !ok {
				// Unlisted routes still require a session once past public mounts.
				sessionGate(next).ServeHTTP(w, r)
				return
			}

			switch {
			case rule.Access == acl.AccessPublic && rule.Permission == "":
				next.ServeHTTP(w, r)
				return
			case rule.Access == acl.AccessAuthenticated,
				rule.Access == acl.AccessSelf,
				rule.Permission != "":
				sessionGate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					principal, ok := PrincipalFromContext(r.Context())
					if !ok {
						resp.HTTPFail(r, w, "session authentication failed", unauthorized)
						return
					}
					// Super admin and general admin may pass permission routes without
					// a resource org yet; vertical grants are checked after load.
					if rule.Permission != "" &&
						!principal.IsPlatformAdministrator &&
						!principal.IsGeneralAdmin &&
						len(principal.Memberships) == 0 &&
						rule.Access != acl.AccessSelf {
						resp.HTTPFail(r, w, "insufficient privileges", forbidden)
						return
					}
					next.ServeHTTP(w, r)
				})).ServeHTTP(w, r)
				return
			default:
				resp.HTTPFail(r, w, "insufficient privileges", forbidden)
				return
			}
		})
	}
}

// ComposeACLPath joins a mounted service path with the request path seen by a
// nested chi router (which may already be stripped of the mount prefix).
func ComposeACLPath(serviceMount, requestPath string) string {
	requestPath = "/" + strings.Trim(requestPath, "/")
	if requestPath == "/" {
		return serviceMount
	}
	if strings.HasPrefix(requestPath, serviceMount+"/") || requestPath == serviceMount {
		return requestPath
	}
	if strings.HasPrefix(requestPath, "/api/") {
		return requestPath
	}
	return serviceMount + requestPath
}
