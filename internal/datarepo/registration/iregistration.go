package registrationrepo

import (
	"context"
	"time"
)

type Registration struct {
	EmailNormalized            string
	Name                       string
	Phone                      *string
	Category                   string
	Status                     string
	RegistrationTransactionIDs []string
	SyncedAt                   time.Time
}

type RevenueSnapshot struct {
	Payload  []byte
	SyncedAt time.Time
}

type DataRepo interface {
	List(ctx context.Context, q, status string) ([]Registration, error)
	GetRevenue(ctx context.Context) (*RevenueSnapshot, error)
	ReplaceSnapshot(ctx context.Context, rows []Registration, payload []byte, syncedAt time.Time) error
}
