package datarepo

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/amqp"
	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/rustfs"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DataStore struct {
	db     *pgxpool.Pool
	kv     *kv.Client
	amqp   *amqp.Client
	rustfs *rustfs.Client
	log    *logger.Logger
	tx     dbqueries.DBTX
}

func NewStore(i *infra.Infra, log *logger.Logger) *DataStore {
	return &DataStore{
		db:     i.DB,
		kv:     i.KV,
		amqp:   i.AMQP,
		rustfs: i.RustFS,
		log:    log,
	}
}

func (d *DataStore) InTx(ctx context.Context, callback func(*DataStore) error) error {
	tx, err := d.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	txStore := &DataStore{
		db:     d.db,
		kv:     d.kv,
		amqp:   d.amqp,
		rustfs: d.rustfs,
		log:    d.log,
		tx:     tx,
	}
	if err = callback(txStore); err != nil {
		return err
	}

	err = tx.Commit(ctx)
	return err
}

func (d *DataStore) dbtx() dbqueries.DBTX {
	if d.tx != nil {
		return d.tx
	}

	return d.db
}
