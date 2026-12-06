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

type LoginUser struct {
	ID                      uuid.UUID          `json:"id"`
	Email                   string             `json:"email"`
	IsPlatformAdministrator bool               `json:"is_platform_administrator"`
	IsGeneralAdmin          bool               `json:"is_general_admin"`
	Memberships             []OrgMembershipDTO `json:"memberships"`
}

type OrgMembershipDTO struct {
	OrgID   uuid.UUID `json:"org_id"`
	OrgSlug string    `json:"org_slug"`
	Role    string    `json:"role"`
}

type LoginResponse struct {
	User    LoginUser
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
	User    LoginUser      `json:"user"`
	Session BrowserSession `json:"session"`
}

type MeHTTPResponse struct {
	User LoginUser `json:"user"`
}

type BrowserSession struct {
	ID            uuid.UUID `json:"id"`
	Identifier    string    `json:"identifier"`
	Audience      string    `json:"audience"`
	IdleExpiresAt time.Time `json:"idle_expires_at"`
	ExpiresAt     time.Time `json:"expires_at"`
}

type AuthenticatedPrincipal struct {
	UserID                  uuid.UUID
	SessionID               uuid.UUID
	Audience                string
	Email                   string
	IsPlatformAdministrator bool
	IsGeneralAdmin          bool
	Memberships             []OrgMembershipDTO
}
