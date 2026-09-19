package authmodels

import (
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
	Email string
}

type ResendEmailVerificationResponse struct {
	Delivery *VerificationDelivery
}

type VerifyEmailRequest struct {
	Secret string
}

type VerifyEmailResponse struct {
	UserID uuid.UUID
}
