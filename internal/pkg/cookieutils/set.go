package cookieutils

import (
	"net/http"
	"time"
)

const SessionCookieName = "convene_session"

// SetSessionCookie writes a browser session cookie. Session audience identifies
// the client class stored in the database and does not alter browser transport.
func SetSessionCookie(w http.ResponseWriter, token string, expiresAt time.Time) {
	maxAge := int(time.Until(expiresAt).Seconds())
	if maxAge < 1 {
		maxAge = 1
	}

	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt.UTC(),
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteNoneMode,
	})
}
