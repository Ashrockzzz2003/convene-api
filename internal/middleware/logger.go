package middleware

import (
	"net/http"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

// For every API request, all the metadata of the API will be logged
func LoggerHandler(log *logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {

		fn := func(w http.ResponseWriter, r *http.Request) {
			var fields []logger.Field
			fields = append(fields,
				logger.String("path", r.URL.Path),
				logger.String("method", r.Method),
				logger.String("user-agent", strings.TrimSpace(r.Header.Get("User-Agent"))),
				logger.String("device-id", strings.TrimSpace(r.Header.Get("Device-Id"))), // for mobile
				logger.String("request-id", strings.TrimSpace(r.Header.Get(literals.ContextKeyRequestID))),
				logger.String("trace-id", strings.TrimSpace(r.Header.Get(literals.ContextKeyTraceID))),
				logger.String("parent-span-id", strings.TrimSpace(r.Header.Get(literals.ContextKeyParentSpanID))),
				logger.String("span-id", strings.TrimSpace(r.Header.Get(literals.ContextKeySpanID))),
			)
			log.Info(r.Context(), "HTTP Logger", fields...)
			next.ServeHTTP(w, r)
		}

		return http.HandlerFunc(fn)
	}
}
