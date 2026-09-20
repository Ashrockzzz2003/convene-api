package devutil

import (
	"context"
	"errors"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

func (r *repoImpl) PingRustFS(ctx context.Context) (bool, error) {
	if r.rustfs == nil {
		return false, errors.New("rustfs is not enabled")
	}

	repoCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := r.rustfs.Ping(repoCtx); err != nil {
		r.log.Error(ctx, "PingRustFS failed", logger.Err(err))
		return false, err
	}
	return true, nil
}
