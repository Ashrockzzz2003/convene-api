package statusupdatemodels

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	v "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

const (
	TargetTypeVenue             = "venue"
	TargetTypeTransportRequest  = "transport_request"
	TargetTypeAccommodationPool = "accommodation_pool"
	TargetTypeAccommodationRoom = "accommodation_room"
	TargetTypeEvent             = "event"
	TargetTypePoster            = "poster"

	SourceManual      = "MANUAL"
	SourceAIGenerated = "AI_GENERATED"

	CategoryInfo           = "INFO"
	CategoryWarning        = "WARNING"
	CategoryBlocker        = "BLOCKER"
	CategoryFinance        = "FINANCE"
	CategoryAccommodation  = "ACCOMMODATION"
	CategoryTransport      = "TRANSPORT"

	SeverityLow      = "LOW"
	SeverityMedium   = "MEDIUM"
	SeverityHigh     = "HIGH"
	SeverityCritical = "CRITICAL"
)

type StatusUpdateDTO struct {
	ID           uuid.UUID       `json:"id"`
	OrgID        uuid.UUID       `json:"org_id"`
	TargetType   string          `json:"target_type"`
	TargetID     uuid.UUID       `json:"target_id"`
	Title        *string         `json:"title,omitempty"`
	Message      string          `json:"message"`
	Category     string          `json:"category"`
	Severity     string          `json:"severity"`
	Source       string          `json:"source"`
	AuthorUserID uuid.UUID       `json:"author_user_id"`
	AuthorName   string          `json:"author_name,omitempty"`
	AuthorEmail  string          `json:"author_email,omitempty"`
	Meta         json.RawMessage `json:"meta,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type ListStatusUpdatesResponse struct {
	Updates []StatusUpdateDTO `json:"updates"`
}

func ParseStatusUpdateID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid status update id")
	}
	return id, nil
}

type ListStatusUpdatesQuery struct {
	OrgID      *uuid.UUID
	TargetType string
	TargetID   *uuid.UUID
}

func ParseListStatusUpdatesQuery(q url.Values) (ListStatusUpdatesQuery, error) {
	out := ListStatusUpdatesQuery{
		TargetType: strings.TrimSpace(q.Get("target_type")),
	}
	if raw := strings.TrimSpace(q.Get("org_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return out, fmt.Errorf("invalid org_id")
		}
		out.OrgID = &id
	}
	if raw := strings.TrimSpace(q.Get("target_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return out, fmt.Errorf("invalid target_id")
		}
		out.TargetID = &id
	}
	if (out.TargetType == "") != (out.TargetID == nil) {
		return out, fmt.Errorf("target_type and target_id must be set together")
	}
	if out.OrgID == nil && out.TargetID == nil {
		return out, fmt.Errorf("org_id or target_type+target_id is required")
	}
	return out, nil
}

type CreateStatusUpdateRequest struct {
	OrgID      uuid.UUID       `json:"org_id"`
	TargetType string          `json:"target_type"`
	TargetID   uuid.UUID       `json:"target_id"`
	Title      *string         `json:"title"`
	Message    string          `json:"message"`
	Category   *string         `json:"category"`
	Severity   *string         `json:"severity"`
	Meta       json.RawMessage `json:"meta"`
}

func (r *CreateStatusUpdateRequest) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.OrgID, v.Required.Error("org_id is required")),
		v.Field(&r.TargetType, v.Required.Error("target_type is required")),
		v.Field(&r.TargetID, v.Required.Error("target_id is required")),
		v.Field(&r.Message, v.Required.Error("message is required")),
	); err != nil {
		return err
	}
	if err := validateTargetType(r.TargetType); err != nil {
		return err
	}
	if r.Category != nil {
		if err := validateCategory(*r.Category); err != nil {
			return err
		}
	}
	if r.Severity != nil {
		if err := validateSeverity(*r.Severity); err != nil {
			return err
		}
	}
	return nil
}

type UpdateStatusUpdateRequest struct {
	Title    *string         `json:"title"`
	Message  *string         `json:"message"`
	Category *string         `json:"category"`
	Severity *string         `json:"severity"`
	Meta     json.RawMessage `json:"meta"`
}

func (r *UpdateStatusUpdateRequest) Validate() error {
	if r.Title == nil && r.Message == nil && r.Category == nil && r.Severity == nil && len(r.Meta) == 0 {
		return fmt.Errorf("at least one field is required")
	}
	if r.Message != nil && strings.TrimSpace(*r.Message) == "" {
		return fmt.Errorf("message cannot be empty")
	}
	if r.Category != nil {
		if err := validateCategory(*r.Category); err != nil {
			return err
		}
	}
	if r.Severity != nil {
		if err := validateSeverity(*r.Severity); err != nil {
			return err
		}
	}
	return nil
}

func validateCategory(c string) error {
	switch strings.ToUpper(strings.TrimSpace(c)) {
	case CategoryInfo, CategoryWarning, CategoryBlocker, CategoryFinance, CategoryAccommodation, CategoryTransport:
		return nil
	default:
		return fmt.Errorf("invalid category")
	}
}

func validateTargetType(t string) error {
	switch strings.TrimSpace(t) {
	case TargetTypeVenue, TargetTypeTransportRequest, TargetTypeAccommodationPool,
		TargetTypeAccommodationRoom, TargetTypeEvent, TargetTypePoster:
		return nil
	default:
		return fmt.Errorf("invalid target_type")
	}
}

func validateSeverity(s string) error {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical:
		return nil
	default:
		return fmt.Errorf("invalid severity")
	}
}
