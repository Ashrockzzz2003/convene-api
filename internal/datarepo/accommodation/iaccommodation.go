package accommodationrepo

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Org struct {
	ID   uuid.UUID
	Slug string
}

type Pool struct {
	ID        uuid.UUID
	OrgID     uuid.UUID
	Name      string
	Location  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Room struct {
	ID        uuid.UUID
	PoolID    uuid.UUID
	Number    string
	Floor     string
	RoomType  string
	Capacity  int
	Notes     *string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Allotment struct {
	ID         uuid.UUID
	RoomID     uuid.UUID
	UserID     uuid.UUID
	GuestName  string
	GuestEmail string
	Notes      *string
	CheckInAt  time.Time
	CheckOutAt time.Time
	AllottedAt time.Time
}

type Request struct {
	ID         uuid.UUID
	OrgID      uuid.UUID
	UserID     uuid.UUID
	Status     string
	CheckInAt  time.Time
	CheckOutAt time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type InsertPoolParams struct {
	ID        uuid.UUID
	OrgID     uuid.UUID
	Name      string
	Location  string
	CreatedAt time.Time
}

type UpdatePoolParams struct {
	ID        uuid.UUID
	Name      string
	Location  string
	UpdatedAt time.Time
}

type InsertRoomParams struct {
	ID        uuid.UUID
	PoolID    uuid.UUID
	Number    string
	Floor     string
	RoomType  string
	Capacity  int
	Notes     *string
	CreatedAt time.Time
}

type UpdateRoomParams struct {
	ID        uuid.UUID
	Number    string
	Floor     string
	RoomType  string
	Capacity  int
	Notes     *string
	UpdatedAt time.Time
}

type InsertAllotmentParams struct {
	ID         uuid.UUID
	RoomID     uuid.UUID
	UserID     uuid.UUID
	GuestName  string
	GuestEmail string
	Notes      *string
	CheckInAt  time.Time
	CheckOutAt time.Time
	AllottedAt time.Time
}

type UpdateAllotmentParams struct {
	ID         uuid.UUID
	Notes      *string
	CheckInAt  time.Time
	CheckOutAt time.Time
}

type InsertRequestParams struct {
	ID         uuid.UUID
	OrgID      uuid.UUID
	UserID     uuid.UUID
	Status     string
	CheckInAt  time.Time
	CheckOutAt time.Time
	CreatedAt  time.Time
}

type DataRepo interface {
	GetOrganizationBySlug(ctx context.Context, slug string) (*Org, error)

	InsertPool(ctx context.Context, p InsertPoolParams) (*Pool, error)
	GetPoolByID(ctx context.Context, id uuid.UUID) (*Pool, error)
	ListPoolsByOrgID(ctx context.Context, orgID uuid.UUID) ([]Pool, error)
	UpdatePool(ctx context.Context, p UpdatePoolParams) (*Pool, error)
	DeletePool(ctx context.Context, id uuid.UUID) error
	CountRoomsByPoolID(ctx context.Context, poolID uuid.UUID) (int64, error)

	InsertRoom(ctx context.Context, p InsertRoomParams) (*Room, error)
	GetRoomByID(ctx context.Context, id uuid.UUID) (*Room, error)
	ListRoomsByPoolID(ctx context.Context, poolID uuid.UUID) ([]Room, error)
	UpdateRoom(ctx context.Context, p UpdateRoomParams) (*Room, error)
	DeleteRoom(ctx context.Context, id uuid.UUID) error
	CountAllotmentsByRoomID(ctx context.Context, roomID uuid.UUID) (int64, error)

	InsertAllotment(ctx context.Context, p InsertAllotmentParams) (*Allotment, error)
	GetAllotmentByID(ctx context.Context, id uuid.UUID) (*Allotment, error)
	ListAllotmentsByRoomID(ctx context.Context, roomID uuid.UUID) ([]Allotment, error)
	ListAllotmentsByPoolID(ctx context.Context, poolID uuid.UUID) ([]Allotment, error)
	GetAllotmentByUserID(ctx context.Context, userID uuid.UUID) (*Allotment, error)
	UpdateAllotment(ctx context.Context, p UpdateAllotmentParams) (*Allotment, error)
	DeleteAllotment(ctx context.Context, id uuid.UUID) error

	InsertRequest(ctx context.Context, p InsertRequestParams) (*Request, error)
	GetOpenRequestByUserID(ctx context.Context, userID uuid.UUID) (*Request, error)
	CancelOpenRequestByUserID(ctx context.Context, userID uuid.UUID, updatedAt time.Time) error
}
