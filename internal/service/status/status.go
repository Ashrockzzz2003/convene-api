package status

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

type serviceImpl struct {
	store *datarepo.DataStore
	log   *logger.Logger
}

func NewService(store *datarepo.DataStore, log *logger.Logger) Service {
	return &serviceImpl{
		store: store,
		log:   log.Named(literals.ServiceStatus),
	}
}

func (s *serviceImpl) GetDbStatus(ctx context.Context) (bool, error) {
	return s.store.GetStatusRepo().PingDb(ctx)
}

func (s *serviceImpl) GetKvStatus(ctx context.Context) (bool, error) {
	return s.store.GetStatusRepo().PingKv(ctx)
}
