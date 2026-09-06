package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
)

func ContentTypeValidator(log *logger.Logger, resp *response.Response,
	contentType ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {

		fn := func(w http.ResponseWriter, r *http.Request) {
			requestContentType := strings.Split(strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type"))), ";")
			if len(requestContentType) == 0 {
				resp.HTTPFail(r, w, contentTypeUnavailable, fmt.Errorf("content unavailable"))
				return
			}

			for _, i := range contentType {
				if i != requestContentType[0] {
					log.Error(r.Context(), contentTypeFailure, logger.Err(fmt.Errorf("%v", contentType)))
					resp.HTTPFail(r, w, contentTypeFailure, fmt.Errorf("%v", contentType))
					return
				}
			}

			next.ServeHTTP(w, r)
		}
		return http.HandlerFunc(fn)
	}
}
