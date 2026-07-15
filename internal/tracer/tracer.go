package tracer

import (
	"context"
	"strings"

	"github.com/google/uuid"
)

// Generates a new trace-id without the hyphens. A 32-character trace-id is
// better compliant and optimized for storage across monitoring and
// observability tools
func NewTraceID() string {
	uid := uuid.New().String()
	return strings.ReplaceAll(uid, "-", "")
}

func AddTraceID(ctx context.Context, traceKey, traceID string) context.Context {
	return context.WithValue(ctx, traceKey, traceID)
}

func TraceFromCtx(ctx context.Context, key ...string) string {
	if len(key) != 0 {

	}
	if id, ok := ctx.Value()
}
