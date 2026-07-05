package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/config"
)

// Returns a middleware that writes the configured CORS resposne headers and
// short-circuits OPTIONS preflight requests to a 200
func SetCORSHeaders(opts config.CORSConfig) func(http.Handler) http.Handler {
	fallbackMethods := fmt.Sprintf("%s,%s,%s,%s,%s",
		http.MethodGet,
		http.MethodPost,
		http.MethodPut,
		http.MethodDelete,
		http.MethodOptions,
	)

	allowOrigins := joinOrFallback(opts.AllowedOrigins, "*")
	allowMethods := joinOrFallback(opts.AllowedMethods, fallbackMethods)
	allowHeaders := joinOrFallback(opts.AllowedHeaders, "*")
	exposeHeaders := strings.Join(opts.ExposeHeaders, ", ")
	maxAge := strconv.Itoa(opts.MaxAgeSeconds)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", allowOrigins)
			h.Set("Access-Control-Allow-Methods", allowMethods)
			h.Set("Access-Control-Allow-Headers", allowHeaders)
			h.Set("Access-Control-Max-Age", maxAge)

			if exposeHeaders != "" {
				h.Set("Access-Control-Expose-Headers", exposeHeaders)
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func joinOrFallback(values []string, fallback string) string {
	out := strings.Join(values, ",")
	if out == "" {
		return fallback
	}
	return out
}
