package statushttp

import (
	"context"
	"net/http"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
)

func (c *Controller) CheckDbStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.srv.GetDbStatus(ctx)
	if err != nil {
		c.log.Error(ctx, "db unreachable", logger.Err(err))
		c.resp.HTTPFail(r, w, "db unreadchable", err)
		return
	}

	c.resp.HTTPSuccess(r, w, http.StatusOK, response.H{
		"status": "postgres is alive!",
	})
}
