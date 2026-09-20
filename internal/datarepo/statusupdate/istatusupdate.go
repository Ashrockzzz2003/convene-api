package statusupdaterepo

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type StatusUpdate struct {
	ID           uuid.UUID
	OrgID        uuid.UUID
	TargetType   string
	TargetID     uuid.UUID
	Title        *string
	Message      string
	Category     string
	Severity     string
	Source       string
	AuthorUserID uuid.UUID
	Meta         json.RawMessage
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type InsertParams struct {
	ID           uuid.UUID
	OrgID        uuid.UUID
	TargetType   string
	TargetID     uuid.UUID
	Title        *string
	Message      string
	Category     string
	Severity     string
	Source       string
	AuthorUserID uuid.UUID
	Meta         json.RawMessage
	CreatedAt    time.Time
}

type UpdateParams struct {
	ID        uuid.UUID
	Title     *string
	Message   string
	Category  string
	Severity  string
	Meta      json.RawMessage
	UpdatedAt time.Time
}

type DataRepo interface {
	Insert(ctx context.Context, p InsertParams) (*StatusUpdate, error)
	GetByID(ctx context.Context, id uuid.UUID) (*StatusUpdate, error)
	Update(ctx context.Context, p UpdateParams) (*StatusUpdate, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ListByTarget(ctx context.Context, targetType string, targetID uuid.UUID) ([]StatusUpdate, error)
	ListByOrgID(ctx context.Context, orgID uuid.UUID) ([]StatusUpdate, error)
}
