package devutil

import (
	"context"
	"errors"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

func (r *repoImpl) PingAMQP(ctx context.Context) (bool, error) {
	if r.amqp == nil {
		return false, errors.New("amqp is not enabled")
	}

	repoCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := r.amqp.Ping(repoCtx); err != nil {
		r.log.Error(ctx, "PingAMQP(rabbitmq) failed", logger.Err(err))
		return false, err
	}
	return true, nil
}
