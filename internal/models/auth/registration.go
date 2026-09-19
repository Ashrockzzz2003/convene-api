package authmodels

import "github.com/google/uuid"

type RegisterRequest struct {
	Name     string
	Email    string
	Password string
}

type RegisterResponse struct {
	UserID   uuid.UUID
	Delivery VerificationDelivery
}
