package aiactionrepo

import (
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/google/uuid"
)

type Action struct {
	ID                   uuid.UUID
	ToolName             string
	HTTPMethod           string
	RequestPath          string
	RequestQuery         map[string]string
	RequestBody          json.RawMessage
	BodySHA256           string
	Destructive          bool
	Summary              string
	ContextLink          string
	Status               string
	ProposerUserID       uuid.UUID
	ProposerEmail        string
	ProposerName         string
	DecidedByUserID      *uuid.UUID
	DecidedByEmail       *string
	DecidedByName        *string
	DecisionNote         *string
	DecidedAt            *time.Time
	ExpiresAt            time.Time
	ExecutedStatusCode   *int
	ExecutedResponseBody *string
	ExecutedAt           *time.Time
	CreatedAt            time.Time
}

type ListFilter struct {
	ProposerUserID *uuid.UUID
	ToolName       string
	Status         string
	Now            time.Time
	Limit          int32
	Offset         int32
}

type Upload struct {
	ID           uuid.UUID
	UploadedBy   uuid.UUID
	ThreadID     string
	OriginalName string
	ContentType  string
	StorageKey   string
	SizeBytes    int64
	CreatedAt    time.Time
}

type DataRepo interface {
	Create(ctx context.Context, action Action) error
	GetByID(ctx context.Context, id uuid.UUID) (*Action, error)
	List(ctx context.Context, filter ListFilter) ([]Action, error)
	ClaimForExecution(ctx context.Context, id, proposerUserID, decidedByUserID uuid.UUID, note *string, now time.Time) (*Action, error)
	CompleteExecution(ctx context.Context, id uuid.UUID, status string, statusCode int, responseBody string, executedAt time.Time) (bool, error)
	Reject(ctx context.Context, id, decidedByUserID uuid.UUID, note *string, now time.Time) (bool, error)
	Cancel(ctx context.Context, id, proposerUserID, decidedByUserID uuid.UUID, note *string, now time.Time) (bool, error)

	InsertUpload(ctx context.Context, upload Upload) (*Upload, error)
	UpdateUploadObject(ctx context.Context, id uuid.UUID, contentType string, sizeBytes int64, createdAt time.Time) (*Upload, error)
	GetUploadByID(ctx context.Context, id uuid.UUID) (*Upload, error)
	GetUploadByUploaderThreadName(ctx context.Context, uploadedBy uuid.UUID, threadID, originalName string) (*Upload, error)
	ListUploadsByUploaderAndThread(ctx context.Context, uploadedBy uuid.UUID, threadID string) ([]Upload, error)
	UploadObject(ctx context.Context, objectKey, contentType string, body io.Reader) error
	PresignDownload(ctx context.Context, objectKey string) (url string, expiresAt time.Time, err error)
}
