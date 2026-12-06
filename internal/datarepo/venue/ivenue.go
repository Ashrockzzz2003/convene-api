package venuerepo

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Venue struct {
	ID          uuid.UUID
	OrgID       uuid.UUID
	Name        string
	Description *string
	Meta        json.RawMessage
	IsHidden    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CreateVenueParams struct {
	ID          uuid.UUID
	OrgID       uuid.UUID
	Name        string
	Description *string
	Meta        json.RawMessage
	IsHidden    bool
	CreatedAt   time.Time
}

type UpdateVenueParams struct {
	ID          uuid.UUID
	Name        string
	Description *string
	Meta        json.RawMessage
	IsHidden    bool
	UpdatedAt   time.Time
}

type Org struct {
	ID   uuid.UUID
	Slug string
}

type DataRepo interface {
	GetOrganizationByID(ctx context.Context, orgID uuid.UUID) (*Org, error)
	InsertVenue(ctx context.Context, p CreateVenueParams) (*Venue, error)
	GetVenueByID(ctx context.Context, id uuid.UUID) (*Venue, error)
	ListVenuesByOrgID(ctx context.Context, orgID uuid.UUID, includeHidden bool) ([]Venue, error)
	ListAllVenues(ctx context.Context, includeHidden bool) ([]Venue, error)
	UpdateVenue(ctx context.Context, p UpdateVenueParams) (*Venue, error)
	SoftHideVenue(ctx context.Context, id uuid.UUID, updatedAt time.Time) (*Venue, error)
}
