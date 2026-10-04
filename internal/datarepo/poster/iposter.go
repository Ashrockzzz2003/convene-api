package posterrepo

import (
	"context"
	"io"
	"time"

	"github.com/google/uuid"
)

type Org struct {
	ID   uuid.UUID
	Slug string
}

type Poster struct {
	ID                uuid.UUID
	LineageID         uuid.UUID
	Version           int
	OrgID             uuid.UUID
	VenueID           *uuid.UUID
	EventID           *uuid.UUID
	Title             string
	Details           string
	PosterType        string
	AudienceType      *string
	Status            string
	VenueName         string
	EventName         *string
	RequestedByUserID uuid.UUID
	AssignedDesigner  *string
	RejectionReason   *string
	DueAt             *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type Attachment struct {
	ID         uuid.UUID
	PosterID   uuid.UUID
	Name       string
	Kind       string
	StorageKey string
	SizeBytes  *int64
	Dimensions *string
	UploadedBy uuid.UUID
	CreatedAt  time.Time
}

type Comment struct {
	ID           uuid.UUID
	PosterID     uuid.UUID
	AuthorUserID uuid.UUID
	Body         string
	CreatedAt    time.Time
}

type TimelineEvent struct {
	ID          uuid.UUID
	PosterID    uuid.UUID
	Version     int
	Kind        string
	Message     string
	Detail      *string
	ActorUserID uuid.UUID
	OccurredAt  time.Time
}

type InsertPosterParams struct {
	ID                uuid.UUID
	LineageID         uuid.UUID
	Version           int
	OrgID             uuid.UUID
	VenueID           *uuid.UUID
	EventID           *uuid.UUID
	Title             string
	Details           string
	PosterType        string
	AudienceType      *string
	Status            string
	VenueName         string
	EventName         *string
	RequestedByUserID uuid.UUID
	AssignedDesigner  *string
	RejectionReason   *string
	DueAt             *time.Time
	CreatedAt         time.Time
}

type InsertAttachmentParams struct {
	ID         uuid.UUID
	PosterID   uuid.UUID
	Name       string
	Kind       string
	StorageKey string
	SizeBytes  *int64
	Dimensions *string
	UploadedBy uuid.UUID
	CreatedAt  time.Time
}

type InsertCommentParams struct {
	ID           uuid.UUID
	PosterID     uuid.UUID
	AuthorUserID uuid.UUID
	Body         string
	CreatedAt    time.Time
}

type InsertTimelineParams struct {
	ID          uuid.UUID
	PosterID    uuid.UUID
	Kind        string
	Message     string
	Detail      *string
	ActorUserID uuid.UUID
	OccurredAt  time.Time
}

type DataRepo interface {
	GetOrganizationBySlug(ctx context.Context, slug string) (*Org, error)
	GetUserName(ctx context.Context, userID uuid.UUID) (string, error)

	InsertPoster(ctx context.Context, p InsertPosterParams) (*Poster, error)
	GetPosterByID(ctx context.Context, id uuid.UUID) (*Poster, error)
	GetHeadByLineageID(ctx context.Context, lineageID uuid.UUID) (*Poster, error)
	GetByLineageAndVersion(ctx context.Context, lineageID uuid.UUID, version int) (*Poster, error)
	ListHeadsByOrg(ctx context.Context, orgID uuid.UUID) ([]Poster, error)
	ListHeadsByVenueID(ctx context.Context, venueID uuid.UUID) ([]Poster, error)
	ListHeadsByEventID(ctx context.Context, eventID uuid.UUID) ([]Poster, error)
	ListVersionsByLineageID(ctx context.Context, lineageID uuid.UUID) ([]Poster, error)
	UpdateHeadStatus(ctx context.Context, rowID uuid.UUID, status, fromStatus string, rejectionReason *string, now time.Time) (*Poster, error)

	InsertAttachment(ctx context.Context, p InsertAttachmentParams) (*Attachment, error)
	GetAttachmentByIDAndLineage(ctx context.Context, attachmentID, lineageID uuid.UUID) (*Attachment, error)
	ListAttachments(ctx context.Context, posterRowID uuid.UUID) ([]Attachment, error)
	InsertComment(ctx context.Context, p InsertCommentParams) (*Comment, error)
	ListComments(ctx context.Context, posterRowID uuid.UUID) ([]Comment, error)
	InsertTimeline(ctx context.Context, p InsertTimelineParams) (*TimelineEvent, error)
	ListTimelineByLineage(ctx context.Context, lineageID uuid.UUID) ([]TimelineEvent, error)

	UploadObject(ctx context.Context, objectKey, contentType string, body io.Reader) (string, error)
	PresignUpload(ctx context.Context, objectKey, contentType string) (url, method string, headers map[string][]string, expiresAt time.Time, err error)
	HeadObject(ctx context.Context, objectKey string) (contentType string, sizeBytes int64, err error)
	PresignDownload(ctx context.Context, objectKey string) (url string, expiresAt time.Time, err error)
}
