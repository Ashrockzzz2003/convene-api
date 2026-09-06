package middleware

import (
	"net/http"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	tracer "github.com/IAmRiteshKoushik/convene-platform/internal/pkg/tracerutils"
)

// Middleware to check and set trace id in the request context if not present in header
func TraceHandler(log *logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			traceID := tracer.TraceFromHeader(r)
			if len(traceID) == 0 {
				traceID = tracer.NewTraceID()
			}

			requestID := tracer.TraceFromHeader(r, literals.ContextKeyRequestID)
			if len(requestID) == 0 {
				requestID = tracer.NewTraceID()
			}

			spanID := tracer.TraceFromHeader(r, literals.ContextKeySpanID)
			if len(spanID) == 0 {
				spanID = tracer.NewTraceID()
			}

			parentSpanID := tracer.TraceFromHeader(r, literals.ContextKeyParentSpanID)
			if len(spanID) == 0 {
				parentSpanID = tracer.NewTraceID()
			}

			ctx = tracer.AddTraceID(ctx, literals.ContextKeyTraceID, traceID)
			ctx = tracer.AddTraceID(ctx, literals.ContextKeyRequestID, requestID)
			ctx = tracer.AddTraceID(ctx, literals.ContextKeySpanID, spanID)
			ctx = tracer.AddTraceID(ctx, literals.ContextKeyParentSpanID, parentSpanID)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)

			traceParent := TraceParentFromHeader(r)
			if len(strings.TrimSpace(traceParent)) > 0 {
				w.Header().Set(literals.ContextKeyTraceParent, traceParent)
			}
		}

		return http.HandlerFunc(fn)
	}
}

// Get Trace Parent from the HTTP header
func TraceParentFromHeader(r *http.Request) string {
	return r.Header.Get(literals.ContextKeyTraceParent)
}
