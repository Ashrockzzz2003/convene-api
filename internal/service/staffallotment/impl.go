package staffallotment

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
)

type impl struct {
	store *datarepo.DataStore
	log   *logger.Logger
	auth  auth.Service
}

func NewService(store *datarepo.DataStore, log *logger.Logger) Service {
	return &impl{
		store: store,
		log:   log.Named(literals.ServiceStaffAllotment),
		auth:  auth.NewService(store, log),
	}
}

func (s *impl) Stop() error {
	return s.auth.Stop()
}

func (s *impl) AuthService() auth.Service {
	return s.auth
}

func (s *impl) withStore(store *datarepo.DataStore) *impl {
	tx := *s
	tx.store = store
	return &tx
}

func (s *impl) inTx(ctx context.Context, fn func(*impl) error) error {
	return s.store.InTx(ctx, func(store *datarepo.DataStore) error {
		return fn(s.withStore(store))
	})
}
