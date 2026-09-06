package auth

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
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

func (s *impl) LoginWithEmailPassword(ctx context.Context, req *models.LoginRequest) (models.LoginResponse, error) {
	return models.LoginResponse{}, nil
}

func (s *impl) Logout(ctx context.Context, req *models.LogoutRequest) (models.LogoutResponse, error) {
	return models.LogoutResponse{}, nil
}
