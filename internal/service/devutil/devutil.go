package devutil

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

type impl struct {
	store *datarepo.DataStore
	log   *logger.Logger
}

func NewService(store *datarepo.DataStore, log *logger.Logger) Service {
	return &impl{
		store: store,
		log:   log.Named(literals.ServiceDevutil),
	}
}

func (s *impl) GetDbStatus(ctx context.Context) (bool, error) {
	return s.store.GetStatusRepo().PingDb(ctx)
}

func (s *impl) GetKvStatus(ctx context.Context) (bool, error) {
	return s.store.GetStatusRepo().PingKv(ctx)
}
