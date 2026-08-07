package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
	"go.uber.org/zap"
)

func RecoverHandler(log *logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {

		fn := func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					stackTrack := debug.Stack()
					err := fmt.Errorf("%v Stack Trace:\n%s", rec, stackTrack)
					log.Error(r.Context(), panicMsg, zap.Error(err))
					response.WithAbortStatus(w, http.StatusInternalServerError)
				}
			}()

			next.ServeHTTP(w, r)
		}

		return http.HandlerFunc(fn)
	}
}
