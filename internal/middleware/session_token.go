package middleware

import (
	"net/http"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/cookieutils"
)

// SessionToken returns the raw login token. A convene_session cookie wins so
// Studio is unchanged. When the cookie is absent, Authorization Bearer carries
// the same token for the MCP.
func SessionToken(r *http.Request) (string, bool) {
	if token, ok := CookieSessionToken(r); ok {
		return token, true
	}
	return bearerToken(r.Header.Get("Authorization"))
}

// CookieSessionToken returns the raw login token ONLY from the convene_session
// browser cookie. It intentionally ignores Authorization Bearer headers so
// human-only HITL endpoints cannot be called with an agent's Bearer token.
func CookieSessionToken(r *http.Request) (string, bool) {
	if cookie, err := r.Cookie(cookieutils.SessionCookieName); err == nil {
		if token := strings.TrimSpace(cookie.Value); token != "" {
			return token, true
		}
	}
	return "", false
}

func bearerToken(header string) (string, bool) {
	const prefix = "bearer "
	if len(header) < len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", false
	}
	token := strings.TrimSpace(header[len(prefix):])
	if token == "" || strings.ContainsAny(token, " \t\r\n") {
		return "", false
	}
	return token, true
}
