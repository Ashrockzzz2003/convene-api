package userrepo

import ()

type DataRepo interface {
	// User lookup
	// CreateUser(ctx context.Context)
	// GetUserByID(ctx context.Context, id uuid.UUID)
	// GetUserByEmail(ctx context.Context, email string)
	// UserExistByEmail(ctx context.Context, email string) (bool, error)

	// Password
	// UpdatePasswordHash(ctx context.Context, userID uuid.UUID, passwordHash string) error

	// Verification
	// MarkEmailVerified(ctx context.Context, userID uuid.UUID) error

	// OTP
	// CreateOTP(ctx context.Context) error

	// Refresh tokens
	// CreateRefreshToken(ctx context.Context) error
	// GetRefreshToken(ctx context.Context) error
	// RevokeRefreshToken(ctx context.Context) error
}
