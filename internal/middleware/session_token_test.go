package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/cookieutils"
)

func TestSessionToken(t *testing.T) {
	t.Parallel()

	cookieReq := httptest.NewRequest(http.MethodGet, "/", nil)
	cookieReq.AddCookie(&http.Cookie{Name: cookieutils.SessionCookieName, Value: "cookie-token"})
	cookieReq.Header.Set("Authorization", "Bearer bearer-token")
	if got, ok := SessionToken(cookieReq); !ok || got != "cookie-token" {
		t.Fatalf("cookie token = %q ok=%v", got, ok)
	}

	bearerReq := httptest.NewRequest(http.MethodGet, "/", nil)
	bearerReq.Header.Set("Authorization", "bearer bearer-token")
	if got, ok := SessionToken(bearerReq); !ok || got != "bearer-token" {
		t.Fatalf("bearer token = %q ok=%v", got, ok)
	}

	empty := httptest.NewRequest(http.MethodGet, "/", nil)
	if _, ok := SessionToken(empty); ok {
		t.Fatal("expected no token")
	}

	spaced := httptest.NewRequest(http.MethodGet, "/", nil)
	spaced.Header.Set("Authorization", "Bearer two tokens")
	if _, ok := SessionToken(spaced); ok {
		t.Fatal("expected bearer with spaces to be rejected")
	}
}

func TestCookieSessionTokenRejectsBearerOnly(t *testing.T) {
	t.Parallel()

	bearerOnly := httptest.NewRequest(http.MethodPost, "/", nil)
	bearerOnly.Header.Set("Authorization", "Bearer agent-token")
	if _, ok := CookieSessionToken(bearerOnly); ok {
		t.Fatal("CookieSessionToken must ignore Authorization Bearer tokens")
	}

	withCookie := httptest.NewRequest(http.MethodPost, "/", nil)
	withCookie.AddCookie(&http.Cookie{Name: cookieutils.SessionCookieName, Value: "browser-cookie"})
	if got, ok := CookieSessionToken(withCookie); !ok || got != "browser-cookie" {
		t.Fatalf("cookie token = %q ok=%v", got, ok)
	}
}
