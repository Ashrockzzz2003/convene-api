package procurementmodels

import (
	"fmt"
	"strings"
	"time"

	v "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
)

const (
	OrgSlugFinance = "finance"

	StatusDraft     = "DRAFT"
	StatusInReview  = "IN_REVIEW"
	StatusApproved  = "APPROVED"
	StatusRejected  = "REJECTED"
	StatusCancelled = "CANCELLED"

	TimelineCreated         = "CREATED"
	TimelineEdited          = "EDITED"
	TimelineStatusChanged   = "STATUS_CHANGED"
	TimelineCommentAdded    = "COMMENT_ADDED"
	TimelineReviewRecorded  = "REVIEW_RECORDED"
	TimelineBillAdded       = "BILL_ADDED"
	TimelineBillEdited      = "BILL_EDITED"
	TimelineVersionUploaded = "VERSION_UPLOADED"
	TimelineDispatched      = "DISPATCHED"
	TimelineUndispatched    = "UNDISPATCHED"

	SettlementNone                = "none"
	SettlementPendingDispatch     = "pending_dispatch"
	SettlementPartiallyDispatched = "partially_dispatched"
	SettlementDispatched          = "dispatched"

	BillCoverageNone    = "none"
	BillCoveragePartial = "partial"
	BillCoverageFull    = "full"
	BillCoverageOver    = "over"
)

type StageAssigneeDTO struct {
	Stage  int32     `json:"stage"`
	UserID uuid.UUID `json:"user_id"`
}

type ReviewerDTO struct {
	UserID    *uuid.UUID `json:"user_id,omitempty"`
	Name      string     `json:"name,omitempty"`
	Email     string     `json:"email,omitempty"`
	Kind      string     `json:"kind"`
	OrgSlug   *string    `json:"org_slug,omitempty"`
	RoleName  *string    `json:"role_name,omitempty"`
	Stage     *int32     `json:"stage,omitempty"`
	Status    string     `json:"status"`
	Reason    *string    `json:"reason,omitempty"`
	DecidedAt *time.Time `json:"decided_at,omitempty"`
}

type ReviewSummaryDTO struct {
	CurrentStage    *int32 `json:"current_stage,omitempty"`
	MandatoryDone   bool   `json:"mandatory_done"`
	FinanceApproved bool   `json:"finance_approved"`
	VerticalSkipped bool   `json:"vertical_skipped"`
}

type CreateProcurementRequest struct {
	VerticalOrgID uuid.UUID  `json:"vertical_org_id"`
	VenueID       *uuid.UUID `json:"venue_id,omitempty"`
	EventID       *uuid.UUID `json:"event_id,omitempty"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	AmountCents   *int64     `json:"amount_cents,omitempty"`
}

func (r CreateProcurementRequest) Validate() error {
	return v.ValidateStruct(&r,
		v.Field(&r.VerticalOrgID, v.Required),
		v.Field(&r.Title, v.Required, v.Length(1, 200)),
		v.Field(&r.Description, v.Length(0, 4000)),
	)
}

type UpdateProcurementRequest struct {
	Title         *string    `json:"title,omitempty"`
	Description   *string    `json:"description,omitempty"`
	AmountCents   *int64     `json:"amount_cents,omitempty"`
	VenueID       *uuid.UUID `json:"venue_id,omitempty"`
	EventID       *uuid.UUID `json:"event_id,omitempty"`
	VerticalOrgID *uuid.UUID `json:"vertical_org_id,omitempty"`
}

func (r UpdateProcurementRequest) Validate() error {
	return v.ValidateStruct(&r,
		v.Field(&r.Title, v.NilOrNotEmpty, v.Length(1, 200)),
		v.Field(&r.Description, v.Length(0, 4000)),
	)
}

type DispatchRequest struct {
	AmountCents int64 `json:"amount_cents"`
}

func (r DispatchRequest) Validate() error {
	if r.AmountCents <= 0 {
		return fmt.Errorf("amount_cents must be positive")
	}
	return nil
}

type SubmitProcurementRequest struct {
	StageAssignees      []StageAssigneeDTO `json:"stage_assignees"`
	OptionalReviewerIDs []uuid.UUID        `json:"optional_reviewer_ids"`
}

func (r SubmitProcurementRequest) Validate() error {
	return nil
}

type RejectRequest struct {
	Reason string `json:"reason"`
}

func (r RejectRequest) Validate() error {
	return v.ValidateStruct(&r, v.Field(&r.Reason, v.Required, v.Length(1, 2000)))
}

type CommentRequest struct {
	Body string `json:"body"`
}

func (r CommentRequest) Validate() error {
	return v.ValidateStruct(&r, v.Field(&r.Body, v.Required, v.Length(1, 4000)))
}

type ProcurementDTO struct {
	ID                   uuid.UUID         `json:"id"`
	OrgID                uuid.UUID         `json:"org_id"`
	VerticalOrgID        uuid.UUID         `json:"vertical_org_id"`
	VenueID              *uuid.UUID        `json:"venue_id,omitempty"`
	EventID              *uuid.UUID        `json:"event_id,omitempty"`
	Title                string            `json:"title"`
	Description          string            `json:"description"`
	AmountCents          *int64            `json:"amount_cents,omitempty"`
	Settlement           string            `json:"settlement"`
	BillCoverage         string            `json:"bill_coverage"`
	DispatchedCents      *int64            `json:"dispatched_cents,omitempty"`
	PendingDispatchCents int64             `json:"pending_dispatch_cents"`
	ReceiptTotalCents    int64             `json:"receipt_total_cents"`
	Status               string            `json:"status"`
	RequestedByUserID    uuid.UUID         `json:"requested_by_user_id"`
	RejectionReason      *string           `json:"rejection_reason,omitempty"`
	CreatedAt            time.Time         `json:"created_at"`
	UpdatedAt            time.Time         `json:"updated_at"`
	Reviewers            []ReviewerDTO     `json:"reviewers,omitempty"`
	ReviewSummary        *ReviewSummaryDTO `json:"review_summary,omitempty"`
	Comments             []CommentDTO      `json:"comments,omitempty"`
	Timeline             []TimelineDTO     `json:"timeline,omitempty"`
	Bills                []BillDTO         `json:"bills,omitempty"`
}

type PoolSummaryDTO struct {
	IncomeRupees          int64 `json:"income_rupees"`
	AvailableRupees       int64 `json:"available_rupees"`
	PendingDispatchRupees int64 `json:"pending_dispatch_rupees"`
	DispatchedRupees      int64 `json:"dispatched_rupees"`
}

type CommentDTO struct {
	ID           uuid.UUID `json:"id"`
	AuthorUserID uuid.UUID `json:"author_user_id"`
	AuthorName   string    `json:"author_name,omitempty"`
	AuthorEmail  string    `json:"author_email,omitempty"`
	Body         string    `json:"body"`
	CreatedAt    time.Time `json:"created_at"`
}

type TimelineDTO struct {
	ID          uuid.UUID `json:"id"`
	Kind        string    `json:"kind"`
	Message     string    `json:"message"`
	Detail      *string   `json:"detail,omitempty"`
	ActorUserID uuid.UUID `json:"actor_user_id"`
	ActorName   string    `json:"actor_name,omitempty"`
	ActorEmail  string    `json:"actor_email,omitempty"`
	OccurredAt  time.Time `json:"occurred_at"`
}

type BillDTO struct {
	ID               uuid.UUID         `json:"id"`
	LineageID        uuid.UUID         `json:"lineage_id"`
	Version          int               `json:"version"`
	VersionRowID     uuid.UUID         `json:"version_row_id"`
	ProcurementID    uuid.UUID         `json:"procurement_id"`
	OrgID            uuid.UUID         `json:"org_id"`
	VerticalOrgID    uuid.UUID         `json:"vertical_org_id"`
	FileName         string            `json:"file_name"`
	FileType         string            `json:"file_type"`
	StorageKey       string            `json:"storage_key"`
	DownloadURL      *string           `json:"download_url,omitempty"`
	ExpiresAt        *time.Time        `json:"expires_at,omitempty"`
	SizeBytes        *int64            `json:"size_bytes,omitempty"`
	AmountCents      *int64            `json:"amount_cents,omitempty"`
	Status           string            `json:"status"`
	UploadedByUserID uuid.UUID         `json:"uploaded_by_user_id"`
	RejectionReason  *string           `json:"rejection_reason,omitempty"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
	Reviewers        []ReviewerDTO     `json:"reviewers,omitempty"`
	ReviewSummary    *ReviewSummaryDTO `json:"review_summary,omitempty"`
	Timeline         []TimelineDTO     `json:"timeline,omitempty"`
}

type CreateBillMeta struct {
	FileName    string `json:"file_name"`
	FileType    string `json:"file_type"`
	AmountCents *int64 `json:"amount_cents,omitempty"`
}

// PresignBillRequest starts a direct client→object-store upload.
type PresignBillRequest struct {
	FileName    string `json:"file_name"`
	FileType    string `json:"file_type"`
	AmountCents *int64 `json:"amount_cents,omitempty"`
}

func (r *PresignBillRequest) Validate() error {
	if strings.TrimSpace(r.FileName) == "" {
		return fmt.Errorf("file_name is required")
	}
	if strings.TrimSpace(r.FileType) == "" {
		return fmt.Errorf("file_type is required")
	}
	return nil
}

// PresignBillResponse tells the client how to PUT the file.
type PresignBillResponse struct {
	BillID     uuid.UUID           `json:"bill_id"`
	StorageKey string              `json:"storage_key"`
	URL        string              `json:"url"`
	Method     string              `json:"method"`
	Headers    map[string][]string `json:"headers"`
	ExpiresAt  time.Time           `json:"expires_at"`
}

// ConfirmBillRequest finalizes a bill after the client PUT succeeded.
type ConfirmBillRequest struct {
	BillID      uuid.UUID `json:"bill_id"`
	FileName    string    `json:"file_name"`
	FileType    string    `json:"file_type"`
	AmountCents *int64    `json:"amount_cents,omitempty"`
}

func (r *ConfirmBillRequest) Validate() error {
	if r.BillID == uuid.Nil {
		return fmt.Errorf("bill_id is required")
	}
	if strings.TrimSpace(r.FileName) == "" {
		return fmt.Errorf("file_name is required")
	}
	if strings.TrimSpace(r.FileType) == "" {
		return fmt.Errorf("file_type is required")
	}
	return nil
}

// UpdateBillRequest edits mutable bill metadata (DRAFT / REJECTED only).
type UpdateBillRequest struct {
	AmountCents *int64 `json:"amount_cents"`
}

func (r *UpdateBillRequest) Validate() error {
	if r.AmountCents == nil {
		return fmt.Errorf("amount_cents is required")
	}
	if *r.AmountCents < 0 {
		return fmt.Errorf("amount_cents must be >= 0")
	}
	return nil
}

// PresignBillFileRequest starts a replace-file upload on an existing bill lineage.
type PresignBillFileRequest struct {
	FileName    string `json:"file_name"`
	FileType    string `json:"file_type"`
	AmountCents *int64 `json:"amount_cents,omitempty"`
}

func (r *PresignBillFileRequest) Validate() error {
	if strings.TrimSpace(r.FileName) == "" {
		return fmt.Errorf("file_name is required")
	}
	if strings.TrimSpace(r.FileType) == "" {
		return fmt.Errorf("file_type is required")
	}
	return nil
}

// PresignBillFileResponse tells the client how to PUT a replacement bill file.
type PresignBillFileResponse struct {
	BillID     uuid.UUID           `json:"bill_id"`
	LineageID  uuid.UUID           `json:"lineage_id"`
	Version    int                 `json:"version"`
	StorageKey string              `json:"storage_key"`
	URL        string              `json:"url"`
	Method     string              `json:"method"`
	Headers    map[string][]string `json:"headers"`
	ExpiresAt  time.Time           `json:"expires_at"`
}

// ConfirmBillFileRequest finalizes a replacement bill file after client PUT.
type ConfirmBillFileRequest struct {
	BillID      uuid.UUID `json:"bill_id"`
	FileName    string    `json:"file_name"`
	FileType    string    `json:"file_type"`
	AmountCents *int64    `json:"amount_cents,omitempty"`
}

func (r *ConfirmBillFileRequest) Validate() error {
	if r.BillID == uuid.Nil {
		return fmt.Errorf("bill_id is required")
	}
	if strings.TrimSpace(r.FileName) == "" {
		return fmt.Errorf("file_name is required")
	}
	if strings.TrimSpace(r.FileType) == "" {
		return fmt.Errorf("file_type is required")
	}
	return nil
}

type ListBillVersionsResponse struct {
	Versions []BillDTO `json:"versions"`
}

func ParseProcurementID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid procurement id")
	}
	return id, nil
}

func ParseBillID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid bill id")
	}
	return id, nil
}

func ParseBillVersion(raw string) (int, error) {
	var n int
	if _, err := fmt.Sscanf(strings.TrimSpace(raw), "%d", &n); err != nil || n < 1 {
		return 0, fmt.Errorf("invalid bill version")
	}
	return n, nil
}

func ParseCommentID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid comment id")
	}
	return id, nil
}

func ParseUserID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, fmt.Errorf("invalid user id")
	}
	_ = is.UUID
	return id, nil
}
