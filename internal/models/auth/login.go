package authmodels

import (
	"time"

	v "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r *LoginRequest) Validate() error {
	return v.ValidateStruct(
		r,
		v.Field(
			&r.Email,
			v.Required.Error("email is required"),
			is.Email.Error("email invalid"),
		),
		v.Field(
			&r.Password,
			v.Required.Error("password is required"),
			v.Length(8, 32).Error("password should be between 8 and 32 characters"),
		),
	)
}

type LoginResponse struct {
	Session IssuedSession
}

type IssuedSession struct {
	ID            uuid.UUID
	Identifier    string
	Token         string
	Audience      string
	IdleExpiresAt time.Time
	ExpiresAt     time.Time
}

type LoginHTTPResponse struct {
	Session BrowserSession `json:"session"`
}

type BrowserSession struct {
	ID            uuid.UUID `json:"id"`
	Identifier    string    `json:"identifier"`
	Audience      string    `json:"audience"`
	IdleExpiresAt time.Time `json:"idle_expires_at"`
	ExpiresAt     time.Time `json:"expires_at"`
}

type AuthenticatedPrincipal struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
	Audience  string
}
