package statushttp

import (
	"context"
	"net/http"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
)

func (c *Controller) CheckAMQPQueueStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.srv.GetAMQPStatus(ctx)
	if err != nil {
		c.log.Error(ctx, "AMQP queue unreachable", logger.Err(err))
		c.resp.HTTPFail(r, w, "AMQP queue unreachable", err)
		return
	}

	c.resp.HTTPSuccess(r, w, http.StatusOK, response.H{
		"status": "rabbitmq is alive!",
	})
}
