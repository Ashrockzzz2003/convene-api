package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
)

// ContentTypeValidator rejects requests whose Content-Type is not in the allowed
// list. Body-less methods (GET/HEAD/OPTIONS/DELETE) are skipped so /health, list,
// and delete routes work without a Content-Type header.
func ContentTypeValidator(log *logger.Logger, resp *response.Response,
	contentType ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(contentType))
	for _, ct := range contentType {
		allowed[strings.ToLower(strings.TrimSpace(ct))] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodDelete:
				next.ServeHTTP(w, r)
				return
			}

			raw := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
			mediaType := strings.TrimSpace(strings.Split(raw, ";")[0])
			if mediaType == "" {
				resp.HTTPFail(r, w, contentTypeUnavailable, fmt.Errorf("content unavailable"))
				return
			}
			if _, ok := allowed[mediaType]; !ok {
				log.Error(r.Context(), contentTypeFailure, logger.Err(fmt.Errorf("%v", contentType)))
				resp.HTTPFail(r, w, contentTypeFailure, fmt.Errorf("%v", contentType))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
