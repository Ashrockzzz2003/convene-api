package event

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Org struct {
	ID   uuid.UUID
	Slug string
}

type Event struct {
	ID          uuid.UUID
	OrgID       uuid.UUID
	VenueID     uuid.UUID
	Name        string
	Description string
	StartAt     time.Time
	EndAt       time.Time
	PosterURL   *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type EventListRow struct {
	ID          uuid.UUID
	OrgID       uuid.UUID
	VenueID     uuid.UUID
	Name        string
	Description string
	StartAt     time.Time
	EndAt       time.Time
	PosterURL   *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	VenueName   string
}

type Speaker struct {
	ID        uuid.UUID
	EventID   uuid.UUID
	UserID    uuid.UUID
	Name      string
	Email     string
	Title     *string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Registration struct {
	ID           uuid.UUID
	EventID      uuid.UUID
	Name         string
	Email        string
	Organization *string
	CreatedAt    time.Time
}

type Entry struct {
	ID             uuid.UUID
	EventID        uuid.UUID
	Kind           string
	RegistrationID *uuid.UUID
	AttendeeName   string
	Email          *string
	Organization   *string
	GateNote       *string
	EnteredBy      uuid.UUID
	EnteredAt      time.Time
	UpdatedAt      time.Time
}

type InsertEventParams struct {
	ID          uuid.UUID
	OrgID       uuid.UUID
	VenueID     uuid.UUID
	Name        string
	Description string
	StartAt     time.Time
	EndAt       time.Time
	PosterURL   *string
	CreatedAt   time.Time
}

type UpdateEventParams struct {
	ID          uuid.UUID
	VenueID     uuid.UUID
	Name        string
	Description string
	StartAt     time.Time
	EndAt       time.Time
	PosterURL   *string
	UpdatedAt   time.Time
}

type InsertSpeakerParams struct {
	ID        uuid.UUID
	EventID   uuid.UUID
	UserID    uuid.UUID
	Name      string
	Email     string
	Title     *string
	CreatedAt time.Time
}

type UpdateSpeakerParams struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Name      string
	Email     string
	Title     *string
	UpdatedAt time.Time
}

type InsertRegistrationParams struct {
	ID           uuid.UUID
	EventID      uuid.UUID
	Name         string
	Email        string
	Organization *string
	CreatedAt    time.Time
}

type InsertEntryParams struct {
	ID             uuid.UUID
	EventID        uuid.UUID
	Kind           string
	RegistrationID *uuid.UUID
	AttendeeName   string
	Email          *string
	Organization   *string
	GateNote       *string
	EnteredBy      uuid.UUID
	EnteredAt      time.Time
}

type UpdateEntryParams struct {
	ID           uuid.UUID
	AttendeeName string
	Email        *string
	Organization *string
	GateNote     *string
	UpdatedAt    time.Time
}

type DataRepo interface {
	GetOrganizationBySlug(ctx context.Context, slug string) (*Org, error)

	InsertEvent(ctx context.Context, p InsertEventParams) (*Event, error)
	GetEventByID(ctx context.Context, id uuid.UUID) (*Event, error)
	ListEventsByOrgID(ctx context.Context, orgID uuid.UUID, venueID *uuid.UUID) ([]EventListRow, error)
	ListEventsByVenueID(ctx context.Context, venueID uuid.UUID) ([]EventListRow, error)
	UpdateEvent(ctx context.Context, p UpdateEventParams) (*Event, error)
	DeleteEvent(ctx context.Context, id uuid.UUID) error
	CountEventEntriesByEventID(ctx context.Context, eventID uuid.UUID) (int64, error)
	CountEventSpeakersByEventID(ctx context.Context, eventID uuid.UUID) (int64, error)

	InsertSpeaker(ctx context.Context, p InsertSpeakerParams) (*Speaker, error)
	GetSpeakerByID(ctx context.Context, id uuid.UUID) (*Speaker, error)
	ListSpeakersByEventID(ctx context.Context, eventID uuid.UUID) ([]Speaker, error)
	UpdateSpeaker(ctx context.Context, p UpdateSpeakerParams) (*Speaker, error)
	DeleteSpeaker(ctx context.Context, id uuid.UUID) error

	InsertRegistration(ctx context.Context, p InsertRegistrationParams) (*Registration, error)
	GetRegistrationByID(ctx context.Context, id uuid.UUID) (*Registration, error)
	ListRegistrationsByEventID(ctx context.Context, eventID uuid.UUID) ([]Registration, error)

	InsertEntry(ctx context.Context, p InsertEntryParams) (*Entry, error)
	GetEntryByID(ctx context.Context, id uuid.UUID) (*Entry, error)
	ListEntriesByEventID(ctx context.Context, eventID uuid.UUID) ([]Entry, error)
	UpdateEntry(ctx context.Context, p UpdateEntryParams) (*Entry, error)
	DeleteEntry(ctx context.Context, id uuid.UUID) error
}
