package devutil

import (
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/amqp"
	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/rustfs"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

type repoImpl struct {
	dbtx   dbqueries.DBTX
	kv     *kv.Client
	amqp   *amqp.Client
	rustfs *rustfs.Client
	log    *logger.Logger
}

func NewRepo(dbtx dbqueries.DBTX, kv *kv.Client, amqpClient *amqp.Client, rustfsClient *rustfs.Client, log *logger.Logger) DataRepo {
	return &repoImpl{
		dbtx:   dbtx,
		kv:     kv,
		amqp:   amqpClient,
		rustfs: rustfsClient,
		log:    log.Named(literals.RepoDevutil),
	}
}
