package middleware

import (
	"net/http"
	"strconv"
	"strings"
)

type CORSConfig struct {
	AllowedOrigins []string `koanf:"allowed_origins"`
	AllowedMethods []string `koanf:"allowed_methods"`
	AllowedHeaders []string `koanf:"allowed_headers"`
	ExposeHeaders  []string `koanf:"expose_headers"`
	MaxAgeSeconds  int      `koanf:"max_age_seconds"`
}

// Returns a middleware that writes the configured CORS resposne headers and
// short-circuits OPTIONS preflight requests to a 200
func SetCORSHeaders(opts CORSConfig) func(http.Handler) http.Handler {
	fallbackMethodsArr := []string{
		http.MethodGet,
		http.MethodPost,
		http.MethodPut,
		http.MethodDelete,
		http.MethodOptions,
	}

	// Defaults
	fallbackMethods := strings.Join(fallbackMethodsArr, ", ")
	fallbackOrigin := "*"
	fallbackHeaders := "*"

	allowOrigins := joinOrFallback(opts.AllowedOrigins, fallbackOrigin)
	allowMethods := joinOrFallback(opts.AllowedMethods, fallbackMethods)
	allowHeaders := joinOrFallback(opts.AllowedHeaders, fallbackHeaders)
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
	if len(values) == 0 {
		return fallback
	}
	return strings.Join(values, ", ")
}
