package auth

import (
	"context"

	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
)

type Service interface {
	Stop() error

	LoginWithEmailPassword(ctx context.Context, req *models.LoginRequest) (models.LoginResponse, error)
	Logout(ctx context.Context, req *models.LogoutRequest) (models.LogoutResponse, error)
}
