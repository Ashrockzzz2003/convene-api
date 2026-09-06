package statushttp

import (
	"context"
	"net/http"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
)

func (c *Controller) CheckKvStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.srv.GetKvStatus(ctx)
	if err != nil {
		c.log.Error(ctx, "kv unreachable", logger.Err(err))
		c.resp.HTTPFail(r, w, "kv unreachable", err)
		return
	}

	c.resp.HTTPSuccess(r, w, http.StatusOK, response.H{
		"status": "postgres is alive!",
	})
}
