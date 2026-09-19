package devutil

import (
	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv"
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
