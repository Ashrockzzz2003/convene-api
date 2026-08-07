package statushttp

import (
	"context"
	"net/http"
	"time"

	literal "github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
)

func CheckHealthStatus(log *logger.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log := log.Named(literal.RouterAuth)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		response.WithJSON(w, http.StatusOK, "Server is alive!", nil)
		log.Info(ctx, "request completed")
	}
}
