package transportrepo

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type LegFields struct {
	Status             *string
	Location           *string
	CampusLocation     *string
	MapsURL            *string
	ExpectedAt         *time.Time
	FleetRegistration  *string
	FleetDriverName    *string
	FleetDriverContact *string
	FleetCarModel      *string
	CabType            *string
	DistanceKm         *float64
	CancellationReason *string

	ChangeIntent             *string
	ChangeMessage            *string
	ChangeProposedLocation   *string
	ChangeProposedMapsURL    *string
	ChangeProposedExpectedAt *time.Time
	ChangeRequestedAt        *time.Time
}

type TransportRequest struct {
	ID              uuid.UUID
	OrgID           uuid.UUID
	RequesterUserID *uuid.UUID
	GuestName       string
	GuestEmail      string
	Notes           *string
	Pickup          LegFields
	Drop            LegFields
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type InsertRequestParams struct {
	ID              uuid.UUID
	OrgID           uuid.UUID
	RequesterUserID *uuid.UUID
	GuestName       string
	GuestEmail      string
	Notes           *string
	Pickup          LegFields
	Drop            LegFields
	CreatedAt       time.Time
}

type UpdateRequestParams struct {
	ID               uuid.UUID
	Notes            *string
	Pickup           LegFields
	Drop             LegFields
	FromPickupStatus *string
	FromDropStatus   *string
	UpdatedAt        time.Time
}

type TransportNotification struct {
	ID        uuid.UUID
	RequestID uuid.UUID
	Audience  string
	Subject   *string
	Message   string
	Extras    json.RawMessage
	SentBy    uuid.UUID
	SentAt    time.Time
}

type InsertNotificationParams struct {
	ID        uuid.UUID
	RequestID uuid.UUID
	Audience  string
	Subject   *string
	Message   string
	Extras    json.RawMessage
	SentBy    uuid.UUID
	SentAt    time.Time
}

type Org struct {
	ID   uuid.UUID
	Slug string
}

type DataRepo interface {
	GetOrganizationBySlug(ctx context.Context, slug string) (*Org, error)
	InsertRequest(ctx context.Context, p InsertRequestParams) (*TransportRequest, error)
	GetRequestByID(ctx context.Context, id uuid.UUID) (*TransportRequest, error)
	ListRequestsByOrgID(ctx context.Context, orgID uuid.UUID) ([]TransportRequest, error)
	GetActiveByRequester(ctx context.Context, userID uuid.UUID) (*TransportRequest, error)
	UpdateRequest(ctx context.Context, p UpdateRequestParams) (*TransportRequest, error)
	InsertNotification(ctx context.Context, p InsertNotificationParams) (*TransportNotification, error)
	ListNotificationsByRequestID(ctx context.Context, requestID uuid.UUID) ([]TransportNotification, error)
}
