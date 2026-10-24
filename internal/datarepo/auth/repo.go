package authrepo

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	ChallengeIdentifierMagicLink  = "email_challenge.magic_link"
	ChallengeIdentifierOtp        = "email_challenge.otp"
	ChallengePurposeVerification  = "email_verification"
	ChallengePurposePasswordReset = "password_reset"
	SessionAudienceMobile         = "mobile"
	SessionAudienceWeb            = "web"
)

type DataRepo interface {
	Register(ctx context.Context, registration Registration) error
	GetUserByEmailNormalized(ctx context.Context, normalizedEmail string) (*UserByEmail, error)
	ProvisionVerifiedUser(ctx context.Context, p ProvisionVerifiedUserParams) error
	UpdatePasswordHash(ctx context.Context, userID uuid.UUID, passwordHash string) error
	ClearDemoPassword(ctx context.Context, userID uuid.UUID) error
	GetResendEligibility(ctx context.Context, normalizedEmail string) (ResendResult, error)
	ReplaceEmailVerificationChallenge(ctx context.Context, userID uuid.UUID, normalizedEmail string, challenge VerificationChallenge, replacedAt time.Time) error
	ConsumeEmailVerification(ctx context.Context, challenge VerificationChallenge, consumedAt time.Time) (uuid.UUID, error)
	ConsumePasswordReset(ctx context.Context, challenge VerificationChallenge, consumedAt time.Time) (uuid.UUID, error)
	GetPasswordLoginCandidate(ctx context.Context, normalizedEmail string) (PasswordLoginCandidate, error)
	CreateInitialSession(ctx context.Context, session InitialSession, issuedAt time.Time) error
	GetActiveSessionByTokenHash(ctx context.Context, tokenHash string, now time.Time) (ActiveSession, error)
}
