package authmodels

import (
	"errors"

	"github.com/google/uuid"
)

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r *RegisterRequest) Validate() error {
	if r == nil || r.Name == "" {
		return errors.New("name is required")
	}
	if err := validateEmail(r.Email); err != nil {
		return err
	}
	if r.Password == "" {
		return ErrPasswordRequired
	}
	if len(r.Password) < 12 {
		return errors.New("password must be at least 12 characters")
	}
	return nil
}

type RegisterResponse struct {
	UserID   uuid.UUID
	Delivery VerificationDelivery
}

type RegistrationAcceptedResponse struct {
	Status string `json:"status"`
}
