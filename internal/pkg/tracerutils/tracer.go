package tracerutils

import (
	"context"
	"net/http"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
)

// Generates a new trace-id without the hyphens. A 32-character trace-id is
// better compliant and optimized for storage across monitoring and
// observability tools
func NewTraceID() string {
	uid := idutils.NewUUID().String()
	return strings.ReplaceAll(uid, "-", "")
}

// Add trace id to passed context
func AddTraceID(ctx context.Context, traceKey, traceID string) context.Context {
	return context.WithValue(ctx, traceKey, traceID)
}

// Get trace id from context
func TraceFromCtx(ctx context.Context, key ...string) string {
	if len(key) != 0 {
		if id, ok := ctx.Value(key[0]).(string); ok {
			return id
		}
	}

	if id, ok := ctx.Value(literals.ContextKeyTraceID).(string); ok {
		return id
	}
	return ""
}

// Inject trace id to the HTTP header
func InjectTraceID(ctx context.Context, r *http.Request) {
	r.Header.Set(literals.ContextKeyTraceID, TraceFromCtx(ctx))
}

// Get trace from the HTTP header
func TraceFromHeader(r *http.Request, key ...string) string {
	if len(key) != 0 {
		return r.Header.Get(key[0])
	}
	return r.Header.Get(literals.ContextKeyTraceID)
}
