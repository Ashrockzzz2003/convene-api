package statusrepo

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/db"
	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv"
	kvqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv/queries"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

type repoImpl struct {
	db  *db.Client
	kv  *kv.Client
	log *logger.Logger
}

func NewRepo(db *db.Client, kv *kv.Client, log *logger.Logger) DataRepo {
	return &repoImpl{
		db:  db,
		kv:  kv,
		log: log.Named(literals.RepoStatus),
	}
}

func (r *repoImpl) PingDb(ctx context.Context) (bool, error) {
	q := dbqueries.New()

	repoCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := q.PingDatabase(repoCtx, r.db.Pg)
	if err != nil {
		r.log.Error(ctx, "failed to ping db", logger.Err(err))
		return false, err
	}
	r.log.Info(ctx, "pinged db successfully")
	return true, nil
}

func (r *repoImpl) PingKv(ctx context.Context) (bool, error) {
	q := kvqueries.New()

	repoCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	_, err := q.PingKv(repoCtx, r.kv.Redis)
	if err != nil {
		r.log.Error(ctx, "failed to ping kv", logger.Err(err))
		return false, err
	}
	r.log.Info(ctx, "pinged kv successfully")
	return true, nil
}
