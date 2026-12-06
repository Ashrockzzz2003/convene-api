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
	ConferenceRole      *string     `json:"conference_role,omitempty"`
	Affiliation         *string     `json:"affiliation,omitempty"`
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
	UserTypeStudent  = "STUDENT"
	UserTypeFaculty  = "FACULTY"
	UserTypeIndustry = "INDUSTRY"
	UserTypeOther    = "OTHER"

	// Conference roles mirror the user_conference_role_check constraint.
	ConferenceRolePaperAuthor              = "PAPER_AUTHOR"
	ConferenceRoleWorkingGroup             = "WORKING_GROUP"
	ConferenceRoleKeynoteSpeaker           = "KEYNOTE_SPEAKER"
	ConferenceRoleConferenceChair          = "CONFERENCE_CHAIR"
	ConferenceRoleProgramChair             = "PROGRAM_CHAIR"
	ConferenceRoleLocalOrganizingChair     = "LOCAL_ORGANIZING_CHAIR"
	ConferenceRolePublicationChair         = "PUBLICATION_CHAIR"
	ConferenceRoleSponsorshipIndustryChair = "SPONSORSHIP_INDUSTRY_CHAIR"
	ConferenceRoleWorkshopChair            = "WORKSHOP_CHAIR"
	ConferenceRoleWorkingGroupChair        = "WORKING_GROUP_CHAIR"
	ConferenceRolePostersChair             = "POSTERS_CHAIR"
	ConferenceRoleWebsiteChair             = "WEBSITE_CHAIR"
	ConferenceRoleOutreachSocialMediaChair = "OUTREACH_SOCIAL_MEDIA_CHAIR"
	ConferenceRoleLocalOrganizingCommittee = "LOCAL_ORGANIZING_COMMITTEE"
	ConferenceRoleSteeringCommittee        = "STEERING_COMMITTEE"
)

var conferenceRoles = map[string]struct{}{
	ConferenceRolePaperAuthor:              {},
	ConferenceRoleWorkingGroup:             {},
	ConferenceRoleKeynoteSpeaker:           {},
	ConferenceRoleConferenceChair:          {},
	ConferenceRoleProgramChair:             {},
	ConferenceRoleLocalOrganizingChair:     {},
	ConferenceRolePublicationChair:         {},
	ConferenceRoleSponsorshipIndustryChair: {},
	ConferenceRoleWorkshopChair:            {},
	ConferenceRoleWorkingGroupChair:        {},
	ConferenceRolePostersChair:             {},
	ConferenceRoleWebsiteChair:             {},
	ConferenceRoleOutreachSocialMediaChair: {},
	ConferenceRoleLocalOrganizingCommittee: {},
	ConferenceRoleSteeringCommittee:        {},
}

type CreateUserRequest struct {
	Name           string      `json:"name"`
	Email          string      `json:"email"`
	Phone          *string     `json:"phone"`
	Type           string      `json:"type"`
	ConferenceRole *string     `json:"conference_role"`
	Affiliation    *string     `json:"affiliation"`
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
	if r.ConferenceRole != nil {
		if _, err := NormalizeConferenceRole(*r.ConferenceRole); err != nil {
			return err
		}
	}
	return nil
}

type UpdateUserRequest struct {
	Name           *string     `json:"name"`
	Phone          *string     `json:"phone"`
	Type           *string     `json:"type"`
	ConferenceRole *string     `json:"conference_role"`
	Affiliation    *string     `json:"affiliation"`
	AddOrgIDs      []uuid.UUID `json:"add_org_ids"`
	RemoveOrgIDs   []uuid.UUID `json:"remove_org_ids"`
}

func (r *UpdateUserRequest) Validate() error {
	if r.Name == nil && r.Phone == nil && r.Type == nil && r.ConferenceRole == nil && r.Affiliation == nil &&
		len(r.AddOrgIDs) == 0 && len(r.RemoveOrgIDs) == 0 {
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
	if r.ConferenceRole != nil {
		if _, err := NormalizeConferenceRole(*r.ConferenceRole); err != nil {
			return err
		}
	}
	return nil
}

// NormalizeUserType maps client input to STUDENT|FACULTY|INDUSTRY|OTHER.
// Empty input defaults to OTHER; the legacy COLLEGE value maps to FACULTY.
func NormalizeUserType(raw string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "", UserTypeOther:
		return UserTypeOther, nil
	case UserTypeStudent:
		return UserTypeStudent, nil
	case UserTypeFaculty, "COLLEGE":
		return UserTypeFaculty, nil
	case UserTypeIndustry:
		return UserTypeIndustry, nil
	default:
		return "", fmt.Errorf("type must be STUDENT, FACULTY, INDUSTRY, or OTHER")
	}
}

// NormalizeConferenceRole upper-cases and validates a conference role. Empty
// input clears the role (nil, nil).
func NormalizeConferenceRole(raw string) (*string, error) {
	role := strings.ToUpper(strings.TrimSpace(raw))
	if role == "" {
		return nil, nil
	}
	if _, ok := conferenceRoles[role]; !ok {
		return nil, fmt.Errorf("invalid conference_role")
	}
	return &role, nil
}

type DeleteUserResponse struct {
	Deleted bool `json:"deleted"`
}
