package auth

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

const (
	verificationChallengeLifetime = 15 * time.Minute
	passwordResetLifetime         = 30 * time.Minute
	sessionIdleLifetime           = 12 * time.Hour
	sessionAbsoluteLifetime       = 30 * 24 * time.Hour
)

type impl struct {
	store *datarepo.DataStore
	log   *logger.Logger
}

func NewService(store *datarepo.DataStore, log *logger.Logger) Service {
	return &impl{
		store: store,
		log:   log.Named(literals.ServiceAuth),
	}
}

// TODO: Setup graceful shutdown for the service if it is used indepdently as a
// microservice, for now not needed.
func (s *impl) Stop() error {
	return nil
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
