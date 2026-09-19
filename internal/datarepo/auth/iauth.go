package authrepo

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	ChallengeIdentifierMagicLink = "magic_link"
	ChallengePurposeVerification = "email_verification"
)

type Registration struct {
	UserID          uuid.UUID
	IdentityID      uuid.UUID
	Name            string
	Email           string
	NormalizedEmail string
	PasswordHash    string
	Challenge       VerificationChallenge
}

type VerificationChallenge struct {
	ID         uuid.UUID
	Identifier string
	Purpose    string
	Value      string
	ExpiresAt  time.Time
}

type ResendResult struct {
	UserID          uuid.UUID
	Email           string
	NormalizedEmail string
	Eligible        bool
}

type DataRepo interface {
	Register(ctx context.Context, registration Registration) error
	GetResendEligibility(ctx context.Context, normalizedEmail string) (ResendResult, error)
	ReplaceEmailVerificationChallenge(ctx context.Context, userID uuid.UUID, normalizedEmail string, challenge VerificationChallenge, replacedAt time.Time) error
	ConsumeEmailVerification(ctx context.Context, challenge VerificationChallenge, consumedAt time.Time) (uuid.UUID, error)
}
