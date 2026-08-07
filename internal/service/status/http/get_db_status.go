package statushttp

import (
	"context"
	"net/http"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/status"
)

func CheckDbStatus(svc status.Service, log *logger.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log := log.Named(literals.RouterStatus)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		_, err := svc.GetDbStatus(ctx)
		if err != nil {
			log.Error(ctx, "db unreachable", logger.Err(err))
			response.WithAbortStatus(w, http.StatusInternalServerError)
			return
		}

		response.WithJSON(w, http.StatusOK, "DB is reachable!", nil)
		log.Info(ctx, "request completed")
	}

}
