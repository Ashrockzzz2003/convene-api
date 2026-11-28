package registrationrepo

import (
	"context"
	"time"
)

type Paper struct {
	PaperID string `json:"paper_id"`
	Title   string `json:"title"`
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
	SyncedAt                   time.Time
}

type RevenueSnapshot struct {
	Payload  []byte
	SyncedAt time.Time
}

type DataRepo interface {
	List(ctx context.Context, q, status string, matchPapers bool) ([]Registration, error)
	GetRevenue(ctx context.Context) (*RevenueSnapshot, error)
	ReplaceSnapshot(ctx context.Context, rows []Registration, payload []byte, syncedAt time.Time) error
}
