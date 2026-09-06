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
				logger.String("PATH", r.URL.Path),
				logger.String("METHOD", r.Method),
				logger.String("USERAGENT", strings.TrimSpace(r.Header.Get("User-Agent"))),
				logger.String("DEVICEID", strings.TrimSpace(r.Header.Get("Device-Id"))), // for mobile
				logger.String("REQUESTID", strings.TrimSpace(r.Header.Get(literals.ContextKeyRequestID))),
				logger.String("TRACEID", strings.TrimSpace(r.Header.Get(literals.ContextKeyTraceID))),
				logger.String("PARENTSPANID", strings.TrimSpace(r.Header.Get(literals.ContextKeyParentSpanID))),
				logger.String("SPANID", strings.TrimSpace(r.Header.Get(literals.ContextKeySpanID))),
			)
			log.Info(r.Context(), "HTTP Logger", fields...)
			next.ServeHTTP(w, r)
		}

		return http.HandlerFunc(fn)
	}
}
