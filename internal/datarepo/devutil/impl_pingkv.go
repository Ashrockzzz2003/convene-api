package devutil

import (
	"context"
	"time"

	kvqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv/queries"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

func (r *repoImpl) PingKv(ctx context.Context) (bool, error) {
	q := kvqueries.New()

	repoCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	_, err := q.PingKv(repoCtx, r.kv.Redis)
	if err != nil {
		r.log.Error(ctx, "PingKv(redis) failed", logger.Err(err))
		return false, err
	}
	return true, nil
}
