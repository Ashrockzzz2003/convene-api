package staffrepo

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID                      uuid.UUID
	Name                    string
	EmailNormalized         string
	EmailVerified           bool
	Phone                   *string
	UserType                string
	ConferenceRole          *string
	Affiliation             *string
	DemoPassword            bool
	State                   string
	IsPlatformAdministrator bool
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

type OrgMembership struct {
	UserID      uuid.UUID
	OrgID       uuid.UUID
	OrgSlug     string
	Role        string
	OrgMemberID uuid.UUID
}

// UserProfileByEmail is a slim lookup for joining guest emails onto other domains.
type UserProfileByEmail struct {
	EmailNormalized string
	UserType        string
	ConferenceRole  *string
}

type UpdateProfileParams struct {
	ID                   uuid.UUID
	Name                 *string
	Phone                *string
	UserType             *string
	UpdateConferenceRole bool
	ConferenceRole       *string
	UpdateAffiliation    bool
	Affiliation          *string
	DemoPassword         *bool
	Now                  time.Time
}

type EnsureMembershipParams struct {
	MemberID uuid.UUID
	OrgID    uuid.UUID
	UserID   uuid.UUID
	// Role is an ORGANIZATION-scoped role name (admin|member). Empty defaults to member.
	Role string
	Now  time.Time
}

type DataRepo interface {
	GetUserByID(ctx context.Context, id uuid.UUID) (*User, error)
	ListUsers(ctx context.Context) ([]User, error)
	ListUsersByOrgIDs(ctx context.Context, orgIDs []uuid.UUID) ([]User, error)
	ListUserProfilesByEmails(ctx context.Context, emails []string) ([]UserProfileByEmail, error)
	UpdateUserProfile(ctx context.Context, p UpdateProfileParams) (*User, error)
	SuspendUser(ctx context.Context, userID, suspendedBy uuid.UUID, reason string, now time.Time) error
	ListMembershipsForUsers(ctx context.Context, userIDs []uuid.UUID) ([]OrgMembership, error)
	EnsureOrgMembership(ctx context.Context, p EnsureMembershipParams) (orgMemberID uuid.UUID, err error)
	DetachOrgMembership(ctx context.Context, orgMemberID uuid.UUID, now time.Time) error
	GetOrgSlug(ctx context.Context, orgID uuid.UUID) (string, error)
	EnsurePlatformRole(ctx context.Context, userID uuid.UUID, roleName string, now time.Time) error
	ListGeneralAdminUserIDs(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]bool, error)
}
