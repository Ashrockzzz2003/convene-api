package procurementrepo

import (
	"context"
	"io"
	"time"

	"github.com/google/uuid"
)

type Procurement struct {
	ID                uuid.UUID
	OrgID             uuid.UUID
	VerticalOrgID     uuid.UUID
	VenueID           *uuid.UUID
	EventID           *uuid.UUID
	Title             string
	Description       string
	AmountCents       *int64
	DispatchedCents   *int64
	DispatchedAt      *time.Time
	Status            string
	RequestedByUserID uuid.UUID
	RejectionReason   *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type Comment struct {
	ID            uuid.UUID
	ProcurementID uuid.UUID
	AuthorUserID  uuid.UUID
	Body          string
	CreatedAt     time.Time
}

type TimelineEvent struct {
	ID            uuid.UUID
	ProcurementID uuid.UUID
	Kind          string
	Message       string
	Detail        *string
	ActorUserID   uuid.UUID
	OccurredAt    time.Time
}

type BillTimelineEvent struct {
	ID          uuid.UUID
	BillID      uuid.UUID
	Kind        string
	Message     string
	Detail      *string
	ActorUserID uuid.UUID
	OccurredAt  time.Time
}

type Bill struct {
	ID               uuid.UUID
	LineageID        uuid.UUID
	Version          int
	ProcurementID    uuid.UUID
	OrgID            uuid.UUID
	VerticalOrgID    uuid.UUID
	FileName         string
	FileType         string
	StorageKey       string
	SizeBytes        *int64
	AmountCents      *int64
	Status           string
	UploadedByUserID uuid.UUID
	RejectionReason  *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type InsertProcurementParams struct {
	ID                uuid.UUID
	OrgID             uuid.UUID
	VerticalOrgID     uuid.UUID
	VenueID           *uuid.UUID
	EventID           *uuid.UUID
	Title             string
	Description       string
	AmountCents       *int64
	Status            string
	RequestedByUserID uuid.UUID
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type ProcurementPool struct {
	ID                uuid.UUID
	AmountCents       *int64
	DispatchedCents   *int64
	ReceiptTotalCents int64
	BillHeadCount     int
}

type UpdateProcurementParams struct {
	ID            uuid.UUID
	Title         string
	Description   string
	AmountCents   *int64
	VenueID       *uuid.UUID
	EventID       *uuid.UUID
	VerticalOrgID uuid.UUID
	UpdatedAt     time.Time
}

type InsertBillParams struct {
	ID               uuid.UUID
	LineageID        uuid.UUID
	Version          int
	ProcurementID    uuid.UUID
	OrgID            uuid.UUID
	VerticalOrgID    uuid.UUID
	FileName         string
	FileType         string
	StorageKey       string
	SizeBytes        *int64
	AmountCents      *int64
	Status           string
	UploadedByUserID uuid.UUID
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type DataRepo interface {
	GetOrganizationBySlug(ctx context.Context, slug string) (uuid.UUID, error)
	GetOrganizationByID(ctx context.Context, id uuid.UUID) (slug string, err error)
	GetUserName(ctx context.Context, userID uuid.UUID) (string, error)

	InsertProcurement(ctx context.Context, p InsertProcurementParams) (*Procurement, error)
	GetProcurementByID(ctx context.Context, id uuid.UUID) (*Procurement, error)
	ListProcurements(ctx context.Context, limit, offset int32) ([]Procurement, error)
	UpdateProcurement(ctx context.Context, p UpdateProcurementParams) (*Procurement, error)
	UpdateProcurementStatus(ctx context.Context, id uuid.UUID, status, fromStatus string, reason *string, now time.Time) (*Procurement, error)
	SetProcurementDispatch(ctx context.Context, id uuid.UUID, dispatchedCents int64, dispatchedAt, now time.Time) (*Procurement, error)
	ClearProcurementDispatch(ctx context.Context, id uuid.UUID, now time.Time) (*Procurement, error)
	ListApprovedProcurementPools(ctx context.Context) ([]ProcurementPool, error)

	InsertComment(ctx context.Context, id, procurementID, author uuid.UUID, body string, now time.Time) (*Comment, error)
	ListComments(ctx context.Context, procurementID uuid.UUID) ([]Comment, error)
	SoftDeleteComment(ctx context.Context, commentID, procurementID uuid.UUID, now time.Time) (int64, error)

	InsertTimeline(ctx context.Context, id, procurementID uuid.UUID, kind, message string, detail *string, actor uuid.UUID, at time.Time) (*TimelineEvent, error)
	ListTimeline(ctx context.Context, procurementID uuid.UUID) ([]TimelineEvent, error)

	InsertBillTimeline(ctx context.Context, id, billID uuid.UUID, kind, message string, detail *string, actor uuid.UUID, at time.Time) (*BillTimelineEvent, error)
	ListBillTimeline(ctx context.Context, billID uuid.UUID) ([]BillTimelineEvent, error)
	ListBillTimelineByLineageID(ctx context.Context, lineageID uuid.UUID) ([]BillTimelineEvent, error)

	InsertBill(ctx context.Context, p InsertBillParams) (*Bill, error)
	GetBillByID(ctx context.Context, id uuid.UUID) (*Bill, error)
	GetBillHeadByLineageID(ctx context.Context, lineageID uuid.UUID) (*Bill, error)
	GetBillByLineageAndVersion(ctx context.Context, lineageID uuid.UUID, version int) (*Bill, error)
	ListBillHeadsByProcurementID(ctx context.Context, procurementID uuid.UUID) ([]Bill, error)
	ListBillVersionsByLineageID(ctx context.Context, lineageID uuid.UUID) ([]Bill, error)
	ListBillsByProcurementID(ctx context.Context, procurementID uuid.UUID) ([]Bill, error)
	ListBills(ctx context.Context, limit, offset int32) ([]Bill, error)
	UpdateBillStatus(ctx context.Context, id uuid.UUID, status, fromStatus string, reason *string, now time.Time) (*Bill, error)
	UpdateBillAmount(ctx context.Context, id uuid.UUID, amountCents *int64, now time.Time) (*Bill, error)
	DeleteBillTimelineByLineageID(ctx context.Context, lineageID uuid.UUID) (int64, error)
	DeleteBillsByLineageID(ctx context.Context, lineageID uuid.UUID) (int64, error)
	DeleteBill(ctx context.Context, id uuid.UUID) (int64, error)

	UploadObject(ctx context.Context, objectKey, contentType string, body io.Reader) (string, error)
	PresignUpload(ctx context.Context, objectKey, contentType string) (url, method string, headers map[string][]string, expiresAt time.Time, err error)
	HeadObject(ctx context.Context, objectKey string) (contentType string, sizeBytes int64, err error)
	PresignDownload(ctx context.Context, objectKey string) (url string, expiresAt time.Time, err error)
}
