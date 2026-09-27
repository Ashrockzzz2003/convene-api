package middleware

import (
	"net/http"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	tracer "github.com/IAmRiteshKoushik/convene-platform/internal/pkg/tracerutils"
)

// For every API request, all the metadata of the API will be logged
func LoggerHandler(log *logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {

		fn := func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			requestID := tracer.TraceFromCtx(ctx, literals.ContextKeyRequestID)
			if requestID == "" {
				requestID = strings.TrimSpace(r.Header.Get(literals.ContextKeyRequestID))
			}
			traceID := tracer.TraceFromCtx(ctx, literals.ContextKeyTraceID)
			if traceID == "" {
				traceID = strings.TrimSpace(r.Header.Get(literals.ContextKeyTraceID))
			}
			spanID := tracer.TraceFromCtx(ctx, literals.ContextKeySpanID)
			if spanID == "" {
				spanID = strings.TrimSpace(r.Header.Get(literals.ContextKeySpanID))
			}
			parentSpanID := tracer.TraceFromCtx(ctx, literals.ContextKeyParentSpanID)
			if parentSpanID == "" {
				parentSpanID = strings.TrimSpace(r.Header.Get(literals.ContextKeyParentSpanID))
			}

			log.Info(ctx, "HTTP Logger",
				logger.String("path", r.URL.Path),
				logger.String("method", r.Method),
				logger.String("user-agent", strings.TrimSpace(r.Header.Get("User-Agent"))),
				logger.String("device-id", strings.TrimSpace(r.Header.Get("Device-Id"))),
				logger.String("request-id", requestID),
				logger.String("trace-id", traceID),
				logger.String("parent-span-id", parentSpanID),
				logger.String("span-id", spanID),
			)
			next.ServeHTTP(w, r)
		}

		return http.HandlerFunc(fn)
	}
}
