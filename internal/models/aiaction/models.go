package aiactionmodels

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	StatusPending   = "PENDING"
	StatusExecuting = "EXECUTING"
	StatusExecuted  = "EXECUTED"
	StatusFailed    = "FAILED"
	StatusRejected  = "REJECTED"
	StatusExpired   = "EXPIRED"
	StatusCancelled = "CANCELLED"
)

const (
	maxSummaryLen     = 500
	maxContextLinkLen = 2048
	maxNoteLen        = 500
	defaultListLimit  = 50
	maxListLimit      = 200

	maxUploadNameLen   = 120
	maxUploadThreadLen = 200
	maxUploadBytes     = 4 * 1024 * 1024
)

var allowedUploadTypes = map[string]string{
	"image/png":       "image/png",
	"image/jpeg":      "image/jpeg",
	"image/jpg":       "image/jpeg",
	"image/pjpeg":     "image/jpeg",
	"image/webp":      "image/webp",
	"image/gif":       "image/gif",
	"application/pdf": "application/pdf",
}

type ProposeRequest struct {
	ToolName     string            `json:"tool_name"`
	HTTPMethod   string            `json:"http_method"`
	RequestPath  string            `json:"request_path"`
	RequestQuery map[string]string `json:"request_query,omitempty"`
	RequestBody  json.RawMessage   `json:"request_body,omitempty"`
	Summary      string            `json:"summary"`
	ContextLink  string            `json:"context_link,omitempty"`
}

func (r *ProposeRequest) Validate() error {
	r.ToolName = strings.TrimSpace(r.ToolName)
	r.HTTPMethod = strings.ToUpper(strings.TrimSpace(r.HTTPMethod))
	r.RequestPath = strings.TrimSpace(r.RequestPath)
	r.Summary = strings.TrimSpace(r.Summary)
	r.ContextLink = strings.TrimSpace(r.ContextLink)

	if r.ToolName == "" {
		return fmt.Errorf("tool_name is required")
	}
	switch r.HTTPMethod {
	case "POST", "PATCH", "PUT":
	default:
		return fmt.Errorf("http_method must be POST, PATCH, or PUT (DELETE is UI-only)")
	}
	if r.RequestPath == "" || !strings.HasPrefix(r.RequestPath, "/") || strings.Contains(r.RequestPath, "..") || strings.ContainsAny(r.RequestPath, "?# \t\r\n") {
		return fmt.Errorf("request_path must be a clean API path starting with /")
	}
	if r.Summary == "" {
		return fmt.Errorf("summary is required")
	}
	if len(r.Summary) > maxSummaryLen {
		return fmt.Errorf("summary must be at most %d characters", maxSummaryLen)
	}
	if err := ValidateContextLink(r.ContextLink); err != nil {
		return err
	}
	if len(r.RequestBody) > 0 && string(r.RequestBody) != "null" && !json.Valid(r.RequestBody) {
		return fmt.Errorf("request_body must be valid JSON")
	}
	return nil
}

// ValidateContextLink checks that a non-empty context_link is an http(s) URL.
func ValidateContextLink(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if len(raw) > maxContextLinkLen {
		return fmt.Errorf("context_link must be at most %d characters", maxContextLinkLen)
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("context_link must be a valid http or https URL")
	}
	return nil
}

type DecisionRequest struct {
	Note *string `json:"note,omitempty"`
}

func (r *DecisionRequest) Validate() error {
	if r == nil || r.Note == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*r.Note)
	if len(trimmed) > maxNoteLen {
		return fmt.Errorf("note must be at most %d characters", maxNoteLen)
	}
	if trimmed == "" {
		r.Note = nil
	} else {
		r.Note = &trimmed
	}
	return nil
}

type ListQuery struct {
	Status   string
	ToolName string
	Mine     bool
	Limit    int32
	Offset   int32
}

func ParseListQuery(values url.Values) (ListQuery, error) {
	q := ListQuery{
		ToolName: strings.TrimSpace(values.Get("tool_name")),
		Limit:    defaultListLimit,
	}
	if rawStatus := strings.ToUpper(strings.TrimSpace(values.Get("status"))); rawStatus != "" {
		switch rawStatus {
		case StatusPending, StatusExecuting, StatusExecuted, StatusFailed, StatusRejected, StatusExpired, StatusCancelled:
			q.Status = rawStatus
		default:
			return q, fmt.Errorf("invalid status %q", rawStatus)
		}
	}
	if rawMine := strings.ToLower(strings.TrimSpace(values.Get("mine"))); rawMine != "" {
		switch rawMine {
		case "true", "1":
			q.Mine = true
		case "false", "0":
			q.Mine = false
		default:
			return q, fmt.Errorf("mine must be true or false")
		}
	}
	if rawLimit := strings.TrimSpace(values.Get("limit")); rawLimit != "" {
		n, err := strconv.Atoi(rawLimit)
		if err != nil || n < 1 || n > maxListLimit {
			return q, fmt.Errorf("limit must be between 1 and %d", maxListLimit)
		}
		q.Limit = int32(n)
	}
	if rawOffset := strings.TrimSpace(values.Get("offset")); rawOffset != "" {
		n, err := strconv.Atoi(rawOffset)
		if err != nil || n < 0 {
			return q, fmt.Errorf("offset must be >= 0")
		}
		q.Offset = int32(n)
	}
	return q, nil
}

func ParseActionID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, fmt.Errorf("invalid action id")
	}
	return id, nil
}

type ActionDTO struct {
	ID                   uuid.UUID         `json:"id"`
	ToolName             string            `json:"tool_name"`
	HTTPMethod           string            `json:"http_method"`
	RequestPath          string            `json:"request_path"`
	RequestQuery         map[string]string `json:"request_query"`
	RequestBody          json.RawMessage   `json:"request_body,omitempty"`
	BodySHA256           string            `json:"body_sha256,omitempty"`
	Destructive          bool              `json:"destructive"`
	Summary              string            `json:"summary"`
	ContextLink          string            `json:"context_link"`
	Status               string            `json:"status"`
	ApprovalURL          string            `json:"approval_url"`
	ProposerUserID       uuid.UUID         `json:"proposer_user_id"`
	ProposerEmail        string            `json:"proposer_email,omitempty"`
	ProposerName         string            `json:"proposer_name,omitempty"`
	DecidedByUserID      *uuid.UUID        `json:"decided_by_user_id,omitempty"`
	DecidedByEmail       *string           `json:"decided_by_email,omitempty"`
	DecidedByName        *string           `json:"decided_by_name,omitempty"`
	DecisionNote         *string           `json:"decision_note,omitempty"`
	DecidedAt            *time.Time        `json:"decided_at,omitempty"`
	ExpiresAt            time.Time         `json:"expires_at"`
	ExecutedStatusCode   *int              `json:"executed_status_code,omitempty"`
	ExecutedResponseBody *string           `json:"executed_response_body,omitempty"`
	ExecutedAt           *time.Time        `json:"executed_at,omitempty"`
	CreatedAt            time.Time         `json:"created_at"`
}

type ListActionsResponse struct {
	Actions []ActionDTO `json:"actions"`
}

type ApproveResponse struct {
	Action           ActionDTO       `json:"action"`
	DownstreamStatus int             `json:"downstream_status"`
	DownstreamBody   json.RawMessage `json:"downstream_body,omitempty"`
}

type CreateUploadRequest struct {
	ThreadID    string `json:"thread_id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Data        string `json:"data"`
	Bytes       []byte `json:"-"`
}

func (r *CreateUploadRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("upload is required")
	}
	r.ThreadID = strings.TrimSpace(r.ThreadID)
	r.Name = strings.TrimSpace(r.Name)
	r.ContentType = allowedUploadTypes[strings.ToLower(strings.TrimSpace(strings.Split(r.ContentType, ";")[0]))]
	r.Data = strings.ReplaceAll(strings.TrimSpace(r.Data), " ", "")

	if r.ThreadID == "" {
		return fmt.Errorf("thread_id is required")
	}
	if len(r.ThreadID) > maxUploadThreadLen {
		return fmt.Errorf("thread_id must be at most %d characters", maxUploadThreadLen)
	}
	for _, c := range r.ThreadID {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
			return fmt.Errorf("thread_id contains invalid characters")
		}
	}

	r.Name = path.Base(strings.ReplaceAll(r.Name, "\\", "/"))
	if r.Name == "" || r.Name == "." || r.Name == ".." {
		return fmt.Errorf("name is required")
	}
	if len(r.Name) > maxUploadNameLen {
		return fmt.Errorf("name must be at most %d characters", maxUploadNameLen)
	}

	if r.ContentType == "" {
		return fmt.Errorf("content_type must be image/png, image/jpeg, image/webp, image/gif, or application/pdf")
	}
	if r.Data == "" {
		return fmt.Errorf("data is required")
	}
	decoded, err := base64.StdEncoding.DecodeString(r.Data)
	if err != nil {
		return fmt.Errorf("data must be valid base64")
	}
	if len(decoded) == 0 {
		return fmt.Errorf("data is required")
	}
	if len(decoded) > maxUploadBytes {
		return fmt.Errorf("file must be at most 4 MiB")
	}
	r.Bytes = decoded
	r.Data = ""
	return nil
}

type ListUploadsQuery struct {
	ThreadID string
}

func ParseListUploadsQuery(values url.Values) (ListUploadsQuery, error) {
	q := ListUploadsQuery{ThreadID: strings.TrimSpace(values.Get("thread_id"))}
	if q.ThreadID == "" {
		return q, fmt.Errorf("thread_id is required")
	}
	if len(q.ThreadID) > maxUploadThreadLen {
		return q, fmt.Errorf("thread_id must be at most %d characters", maxUploadThreadLen)
	}
	return q, nil
}

func ParseUploadID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, fmt.Errorf("invalid upload id")
	}
	return id, nil
}

type UploadDTO struct {
	ID           uuid.UUID `json:"id"`
	OriginalName string    `json:"original_name"`
	ContentType  string    `json:"content_type"`
	SizeBytes    int64     `json:"size_bytes"`
	CreatedAt    time.Time `json:"created_at"`
}

type ListUploadsResponse struct {
	Uploads []UploadDTO `json:"uploads"`
}

type UploadDownloadDTO struct {
	ID           uuid.UUID `json:"id"`
	OriginalName string    `json:"original_name"`
	ContentType  string    `json:"content_type"`
	SizeBytes    int64     `json:"size_bytes"`
	DownloadURL  string    `json:"download_url"`
	ExpiresAt    time.Time `json:"expires_at"`
}
