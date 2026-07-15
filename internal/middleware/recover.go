package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"go.uber.org/zap"
)

func RecoverHandler(log *logger.Logger, respWrapper response.Response) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {

		fn := func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					stackTrack := debug.Stack()
					err := fmt.Errorf("%v Stack Trace:\n%s", rec, stackTrack)
					log.Error(r.Context(), panicMsg, zap.Error(err))
					respWrapper.HTTPFail(r, w, panicMsg, err)
				}
			}()

			next.ServeHTTP(w, r)
		}

		return http.HandlerFunc(fn)
	}
}
