package authmodels

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type VerificationDelivery struct {
	Recipient  string
	Identifier string
	Purpose    string
	Secret     string
	ExpiresAt  time.Time
}

type ResendEmailVerificationRequest struct {
	Email string `json:"email"`
}

func (r *ResendEmailVerificationRequest) Validate() error {
	if r == nil {
		return ErrEmailRequired
	}
	return validateEmail(r.Email)
}

type ResendEmailVerificationResponse struct {
	Delivery *VerificationDelivery
}

type VerifyEmailRequest struct {
	Secret string `json:"secret"`
}

func (r *VerifyEmailRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Secret) == "" {
		return errors.New("verification secret is required")
	}
	return nil
}

type VerifyEmailResponse struct {
	UserID uuid.UUID
}

type EmailVerificationAcceptedResponse struct {
	Status string `json:"status"`
}
