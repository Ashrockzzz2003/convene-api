package devutil

import (
	"context"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

func (r *repoImpl) PingDb(ctx context.Context) (bool, error) {
	q := dbqueries.New()

	repoCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := q.PingDatabase(repoCtx, r.dbtx)
	if err != nil {
		r.log.Error(ctx, "PingDatabase(pg) failed", logger.Err(err))
		return false, err
	}
	return true, nil
}
