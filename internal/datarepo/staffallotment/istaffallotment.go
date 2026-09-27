package staffallotmentrepo

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type StaffAllotment struct {
	ID          uuid.UUID
	OrgID       uuid.UUID
	OrgMemberID uuid.UUID
	TargetType  string
	TargetID    uuid.UUID
	VenueID     *uuid.UUID
	Title       string
	Description *string
	Status      string
	StartAt     *time.Time
	EndAt       *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type OrgMember struct {
	ID     uuid.UUID
	OrgID  uuid.UUID
	UserID uuid.UUID
	State  string
}

type InsertParams struct {
	ID          uuid.UUID
	OrgID       uuid.UUID
	OrgMemberID uuid.UUID
	TargetType  string
	TargetID    uuid.UUID
	VenueID     *uuid.UUID
	Title       string
	Description *string
	Status      string
	StartAt     *time.Time
	EndAt       *time.Time
	CreatedAt   time.Time
}

type UpdateParams struct {
	ID          uuid.UUID
	OrgMemberID uuid.UUID
	VenueID     *uuid.UUID
	Title       string
	Description *string
	Status      string
	FromStatus  string
	StartAt     *time.Time
	EndAt       *time.Time
	UpdatedAt   time.Time
}

type DataRepo interface {
	GetOrgMemberByOrgAndUser(ctx context.Context, orgID, userID uuid.UUID) (*OrgMember, error)
	ListOrgMembersByUser(ctx context.Context, userID uuid.UUID) ([]OrgMember, error)
	Insert(ctx context.Context, p InsertParams) (*StaffAllotment, error)
	GetByID(ctx context.Context, id uuid.UUID) (*StaffAllotment, error)
	ListByTarget(ctx context.Context, targetType string, targetID uuid.UUID) ([]StaffAllotment, error)
	Update(ctx context.Context, p UpdateParams) (*StaffAllotment, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ListByOrgID(ctx context.Context, orgID uuid.UUID) ([]StaffAllotment, error)
	ListByVenueID(ctx context.Context, venueID uuid.UUID) ([]StaffAllotment, error)
	ListByOrgMemberIDs(ctx context.Context, memberIDs []uuid.UUID) ([]StaffAllotment, error)
}
