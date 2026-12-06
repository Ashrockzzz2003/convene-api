package auth

import (
	"context"

	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
)

type Service interface {
	Stop() error

	Register(ctx context.Context, req *models.RegisterRequest) (models.RegisterResponse, error)
	ResendEmailVerification(ctx context.Context, req *models.ResendEmailVerificationRequest) (models.ResendEmailVerificationResponse, error)
	VerifyEmail(ctx context.Context, req *models.VerifyEmailRequest) (models.VerifyEmailResponse, error)
	ForgotPassword(ctx context.Context, req *models.ForgotPasswordRequest) error
	ResetPassword(ctx context.Context, req *models.ResetPasswordRequest) error
	LoginWithEmailPassword(ctx context.Context, req *models.LoginRequest) (models.LoginResponse, error)
	ValidateSession(ctx context.Context, token string) (models.AuthenticatedPrincipal, error)
	Logout(ctx context.Context, req *models.LogoutRequest) (models.LogoutResponse, error)
}
