package authrepo

import (
	"time"

	"github.com/google/uuid"
)

type Registration struct {
	UserID          uuid.UUID
	IdentityID      uuid.UUID
	Name            string
	EmailNormalized string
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
	EmailNormalized string
	Eligible        bool
}

type PasswordLoginCandidate struct {
	UserID                  uuid.UUID
	EmailNormalized         string
	PasswordHash            string
	Eligible                bool
	IsPlatformAdministrator bool
}

type UserByEmail struct {
	ID              uuid.UUID
	Name            string
	EmailNormalized string
	EmailVerified   bool
	State           string
}

type ProvisionVerifiedUserParams struct {
	UserID          uuid.UUID
	IdentityID      uuid.UUID
	Name            string
	EmailNormalized string
	PasswordHash    string
}

type InitialSession struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	Identifier    string
	TokenHash     string
	Audience      string
	IdleExpiresAt time.Time
	ExpiresAt     time.Time
}

type ActiveSession struct {
	ID                      uuid.UUID
	UserID                  uuid.UUID
	Audience                string
	EmailNormalized         string
	IsPlatformAdministrator bool
}
