package registrationrepo

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Paper struct {
	PaperID string `json:"paper_id"`
	Title   string `json:"title"`
}

type Group struct {
	ID               string
	Institution      string
	CoordinatorName  string
	CoordinatorEmail string
}

type DeskPerson struct {
	Email string
	Name  string
}

type Registration struct {
	EmailNormalized            string
	Name                       string
	Phone                      *string
	Affiliation                string
	Category                   string
	Status                     string
	RegistrationTransactionIDs []string
	Papers                     []Paper
	ArrivalDate                *time.Time
	DepartureDate              *time.Time
	NeedsAccommodation         bool
	Group                      *Group
	PresentAt                  *time.Time
	PresentByUserID            *uuid.UUID
	PresentBy                  *DeskPerson
	KitIssuedAt                *time.Time
	KitIssuedByUserID          *uuid.UUID
	KitIssuedBy                *DeskPerson
	SyncedAt                   time.Time
}

type ListParams struct {
	Q           string
	Status      string
	MatchPapers bool
	Present     *bool
	KitIssued   *bool
}

type RevenueSnapshot struct {
	Payload  []byte
	SyncedAt time.Time
}

type DataRepo interface {
	List(ctx context.Context, p ListParams) ([]Registration, error)
	GetByEmail(ctx context.Context, emailNormalized string) (*Registration, error)
	UpdateDesk(ctx context.Context, emailNormalized string, presentAt *time.Time, presentBy *uuid.UUID, kitIssuedAt *time.Time, kitIssuedBy *uuid.UUID) (*Registration, error)
	GetRevenue(ctx context.Context) (*RevenueSnapshot, error)
	ReplaceSnapshot(ctx context.Context, rows []Registration, payload []byte, syncedAt time.Time) error
}
