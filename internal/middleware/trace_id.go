package mw

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

type traceIDContextKey string

const TraceIDKey traceIDContextKey = "traceID"

const TraceHeader traceIDContextKey = "X-Trace-ID"

func TraceIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := r.Header.Get(string(TraceHeader))
		if traceID == "" {
			traceID = uuid.New().String()
		}

		// Inject the trace-ID
		ctx := context.WithValue(r.Context(), TraceIDKey, traceID)
		r = r.WithContext(ctx)

		w.Header().Set(string(TraceHeader), traceID)

		next.ServeHTTP(w, r)
	})

}

func GetTraceID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if traceID, ok := ctx.Value(TraceIDKey).(string); ok {
		return traceID
	}
	return ""
}
