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
	ID               uuid.UUID
	PoolID           uuid.UUID
	Number           string
	Floor            string
	RoomType         string
	Capacity         int
	Gender           string
	AC               bool
	AttachedBathroom bool
	Notes            *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// RoomWithOccupancy is a room joined to its pool plus the number of beds
// currently taken by active (CONFIRMED or unexpired PENDING) allotments.
type RoomWithOccupancy struct {
	Room
	PoolName     string
	PoolLocation string
	Occupied     int
}

type Allotment struct {
	ID                         uuid.UUID
	RoomID                     uuid.UUID
	UserID                     uuid.UUID
	GuestName                  string
	GuestEmail                 string
	GuestPhone                 *string
	GuestGender                *string
	Status                     string
	Source                     string
	PartnerRef                 *string
	RegistrationTransactionIDs []string
	PaymentTransactionID       *string
	PaymentAmount              *float64
	PaidAt                     *time.Time
	Notes                      *string
	CheckInAt                  time.Time
	CheckOutAt                 time.Time
	ExpiresAt                  *time.Time
	ConfirmedAt                *time.Time
	AllottedAt                 time.Time
	UpdatedAt                  time.Time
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
	ID               uuid.UUID
	PoolID           uuid.UUID
	Number           string
	Floor            string
	RoomType         string
	Capacity         int
	Gender           string
	AC               bool
	AttachedBathroom bool
	Notes            *string
	CreatedAt        time.Time
}

type UpdateRoomParams struct {
	ID               uuid.UUID
	Number           string
	Floor            string
	RoomType         string
	Capacity         int
	Gender           string
	AC               bool
	AttachedBathroom bool
	Notes            *string
	UpdatedAt        time.Time
}

// RoomFilter narrows ListRoomsWithOccupancy; nil fields match everything.
// Sharing is derived from capacity > 1.
type RoomFilter struct {
	Gender           *string
	AC               *bool
	AttachedBathroom *bool
	Sharing          *bool
}

// StayWindow is a half-open [CheckIn, CheckOut) used for occupancy overlap.
type StayWindow struct {
	CheckIn  time.Time
	CheckOut time.Time
}

type InsertAllotmentParams struct {
	ID                         uuid.UUID
	RoomID                     uuid.UUID
	UserID                     uuid.UUID
	GuestName                  string
	GuestEmail                 string
	GuestPhone                 *string
	GuestGender                *string
	Status                     string
	Source                     string
	PartnerRef                 *string
	RegistrationTransactionIDs []string
	Notes                      *string
	CheckInAt                  time.Time
	CheckOutAt                 time.Time
	ExpiresAt                  *time.Time
	ConfirmedAt                *time.Time
	AllottedAt                 time.Time
}

type UpdateAllotmentParams struct {
	ID         uuid.UUID
	RoomID     uuid.UUID
	Notes      *string
	CheckInAt  time.Time
	CheckOutAt time.Time
	UpdatedAt  time.Time
}

type ConfirmAllotmentParams struct {
	ID                   uuid.UUID
	PaymentTransactionID string
	PaymentAmount        *float64
	PaidAt               *time.Time
	ConfirmedAt          time.Time
}

type PatchAllotmentSyncFieldsParams struct {
	ID                         uuid.UUID
	RegistrationTransactionIDs []string
	UpdatedAt                  time.Time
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
	// GetRoomByIDForUpdate locks the room row for the rest of the transaction so
	// concurrent allocations into the same room serialize on the capacity check.
	GetRoomByIDForUpdate(ctx context.Context, id uuid.UUID) (*Room, error)
	ListRoomsByPoolID(ctx context.Context, poolID uuid.UUID) ([]Room, error)
	ListRoomsWithOccupancy(ctx context.Context, orgID uuid.UUID, f RoomFilter, now time.Time, stay StayWindow) ([]RoomWithOccupancy, error)
	UpdateRoom(ctx context.Context, p UpdateRoomParams) (*Room, error)
	UpdateRoomPoolID(ctx context.Context, roomID, poolID uuid.UUID, updatedAt time.Time) (*Room, error)
	DeleteRoom(ctx context.Context, id uuid.UUID) error
	CountActiveAllotmentsByRoomID(ctx context.Context, roomID uuid.UUID, now time.Time, stay StayWindow) (int64, error)

	InsertAllotment(ctx context.Context, p InsertAllotmentParams) (*Allotment, error)
	GetAllotmentByID(ctx context.Context, id uuid.UUID) (*Allotment, error)
	GetAllotmentByIDForUpdate(ctx context.Context, id uuid.UUID) (*Allotment, error)
	ListActiveAllotmentsByGuestEmail(ctx context.Context, emailNormalized string, now time.Time) ([]Allotment, error)
	ListActiveAllotmentsByRoomID(ctx context.Context, roomID uuid.UUID, now time.Time) ([]Allotment, error)
	ListActiveAllotmentsByOrgID(ctx context.Context, orgID uuid.UUID, now time.Time) ([]Allotment, error)
	GetActiveAllotmentByUserID(ctx context.Context, userID uuid.UUID, now time.Time) (*Allotment, error)
	UpdateAllotment(ctx context.Context, p UpdateAllotmentParams) (*Allotment, error)
	ConfirmAllotment(ctx context.Context, p ConfirmAllotmentParams) (*Allotment, error)
	PatchAllotmentSyncFields(ctx context.Context, p PatchAllotmentSyncFieldsParams) (*Allotment, error)
	// ExpireStaleAllotments flips PENDING holds whose expires_at <= now to EXPIRED
	// and returns how many rows changed.
	ExpireStaleAllotments(ctx context.Context, now time.Time) (int64, error)
	DeleteAllotment(ctx context.Context, id uuid.UUID) error

	InsertRequest(ctx context.Context, p InsertRequestParams) (*Request, error)
	GetOpenRequestByUserID(ctx context.Context, userID uuid.UUID) (*Request, error)
	CancelOpenRequestByUserID(ctx context.Context, userID uuid.UUID, updatedAt time.Time) error
}
