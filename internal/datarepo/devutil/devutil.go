package devutil

import (
	"context"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv"
	kvqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv/queries"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

type repoImpl struct {
	dbtx dbqueries.DBTX
	kv   *kv.Client
	log  *logger.Logger
}

func NewRepo(dbtx dbqueries.DBTX, kv *kv.Client, log *logger.Logger) DataRepo {
	return &repoImpl{
		dbtx: dbtx,
		kv:   kv,
		log:  log.Named(literals.RepoDevutil),
	}
}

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
