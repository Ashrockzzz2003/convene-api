package datarepo

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/db"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

type DataStore struct {
	db  *db.Client
	kv  *kv.Client
	log *logger.Logger
}

func NewStore(i *infra.Infra, log *logger.Logger) *DataStore {
	return &DataStore{
		db:  i.DB,
		kv:  i.KV,
		log: log,
	}
}

func (d *DataStore) InTx(ctx context.Context, callback func(*DataStore) error) error {
	tx, err := d.db.Pg.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	txStore := &DataStore{}
	if err = callback(txStore); err != nil {
		return err
	}

	err = tx.Commit(ctx)
	return err
}
