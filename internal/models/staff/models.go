package staffmodels

import (
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"time"

	v "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

type OrgRefDTO struct {
	OrgID    uuid.UUID `json:"org_id"`
	OrgSlug  string    `json:"org_slug"`
	Role     string    `json:"role"`
	MemberID uuid.UUID `json:"member_id"`
}

type UserDTO struct {
	ID                  uuid.UUID   `json:"id"`
	Name                string      `json:"name"`
	Email               string      `json:"email"`
	Phone               *string     `json:"phone,omitempty"`
	Type                string      `json:"type"`
	DemoPassword        bool        `json:"demo_password"`
	State               string      `json:"state"`
	IsGeneralAdmin      bool        `json:"is_general_admin"`
	Orgs                []OrgRefDTO `json:"orgs"`
	ProvisionalPassword *string     `json:"provisional_password,omitempty"`
	CreatedAt           time.Time   `json:"created_at"`
	UpdatedAt           time.Time   `json:"updated_at"`
}

type ListUsersResponse struct {
	Users []UserDTO `json:"users"`
}

type ListUsersQuery struct {
	OrgID *uuid.UUID
	Q     string
}

func ParseListUsersQuery(q url.Values) (ListUsersQuery, error) {
	out := ListUsersQuery{Q: strings.TrimSpace(q.Get("q"))}
	if raw := strings.TrimSpace(q.Get("org_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return out, fmt.Errorf("invalid org_id")
		}
		out.OrgID = &id
	}
	return out, nil
}

func ParseUserID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user id")
	}
	return id, nil
}

const (
	UserTypeCollege = "COLLEGE"
	UserTypeStudent = "STUDENT"
	UserTypeOther   = "OTHER"
)

type CreateUserRequest struct {
	Name           string      `json:"name"`
	Email          string      `json:"email"`
	Phone          *string     `json:"phone"`
	Type           string      `json:"type"`
	OrgIDs         []uuid.UUID `json:"org_ids"`
	// OrgRole is the ORGANIZATION role for all org_ids: "admin" or "member" (default).
	// Assigning "admin" requires platform or general admin.
	OrgRole        string `json:"org_role"`
	IsGeneralAdmin bool   `json:"is_general_admin"`
	// DemoPassword is temporary: when true, the account password is set to
	// "acmamrita" (including resets for existing emails) and returned as
	// provisional_password. Remove once real invite/password flow is live.
	DemoPassword bool `json:"demo_password"`
}

func (r *CreateUserRequest) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.Name, v.Required.Error("name is required")),
		v.Field(&r.Email, v.Required.Error("email is required")),
	); err != nil {
		return err
	}
	if _, err := mail.ParseAddress(strings.TrimSpace(r.Email)); err != nil {
		return fmt.Errorf("invalid email")
	}
	role := strings.TrimSpace(r.OrgRole)
	if role != "" && role != "admin" && role != "member" {
		return fmt.Errorf("org_role must be admin or member")
	}
	if _, err := NormalizeUserType(r.Type); err != nil {
		return err
	}
	return nil
}

type UpdateUserRequest struct {
	Name         *string     `json:"name"`
	Phone        *string     `json:"phone"`
	Type         *string     `json:"type"`
	AddOrgIDs    []uuid.UUID `json:"add_org_ids"`
	RemoveOrgIDs []uuid.UUID `json:"remove_org_ids"`
}

func (r *UpdateUserRequest) Validate() error {
	if r.Name == nil && r.Phone == nil && r.Type == nil && len(r.AddOrgIDs) == 0 && len(r.RemoveOrgIDs) == 0 {
		return fmt.Errorf("at least one field is required")
	}
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if r.Type != nil {
		if _, err := NormalizeUserType(*r.Type); err != nil {
			return err
		}
	}
	return nil
}

// NormalizeUserType maps client input to COLLEGE|STUDENT|OTHER.
// Empty input defaults to OTHER.
func NormalizeUserType(raw string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "", UserTypeOther:
		return UserTypeOther, nil
	case UserTypeCollege:
		return UserTypeCollege, nil
	case UserTypeStudent:
		return UserTypeStudent, nil
	default:
		return "", fmt.Errorf("type must be COLLEGE, STUDENT, or OTHER")
	}
}

type DeleteUserResponse struct {
	Deleted bool `json:"deleted"`
}
