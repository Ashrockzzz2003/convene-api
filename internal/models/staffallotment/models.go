package staffallotmentmodels

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	v "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

const TargetTypeVenue               = "venue"
const TargetTypeTransportRequest    = "transport_request"
const TargetTypeAccommodationPool   = "accommodation_pool"
const TargetTypeAccommodationRoom   = "accommodation_room"
const TargetTypeEvent               = "event"
const TargetTypePoster              = "poster"

type StaffAllotmentDTO struct {
	ID          uuid.UUID  `json:"id"`
	OrgID       uuid.UUID  `json:"org_id"`
	OrgMemberID uuid.UUID  `json:"org_member_id"`
	TargetType  string     `json:"target_type"`
	TargetID    uuid.UUID  `json:"target_id"`
	VenueID     *uuid.UUID `json:"venue_id,omitempty"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	Status      string     `json:"status"`
	StartAt     *time.Time `json:"start_at,omitempty"`
	EndAt       *time.Time `json:"end_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ListStaffAllotmentsResponse struct {
	Allotments []StaffAllotmentDTO `json:"allotments"`
}

func ParseStaffAllotmentID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid staff allotment id")
	}
	return id, nil
}

type ListStaffAllotmentsQuery struct {
	OrgID      *uuid.UUID
	TargetType string
	TargetID   *uuid.UUID
	VenueID    *uuid.UUID
	Mine       bool
}

func ParseListStaffAllotmentsQuery(q url.Values) (ListStaffAllotmentsQuery, error) {
	out := ListStaffAllotmentsQuery{
		TargetType: strings.TrimSpace(q.Get("target_type")),
		Mine:       q.Get("mine") == "true",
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
	if raw := strings.TrimSpace(q.Get("venue_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return out, fmt.Errorf("invalid venue_id")
		}
		out.VenueID = &id
	}
	if (out.TargetType == "") != (out.TargetID == nil) {
		return out, fmt.Errorf("target_type and target_id must be set together")
	}
	return out, nil
}

type CreateStaffAllotmentRequest struct {
	OrgID       uuid.UUID  `json:"org_id"`
	TargetType  string     `json:"target_type"`
	TargetID    uuid.UUID  `json:"target_id"`
	UserID      uuid.UUID  `json:"user_id"`
	VenueID     *uuid.UUID `json:"venue_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	Status      *string    `json:"status"`
	StartAt     *time.Time `json:"start_at"`
	EndAt       *time.Time `json:"end_at"`
}

func (r *CreateStaffAllotmentRequest) Validate() error {
	return v.ValidateStruct(
		r,
		v.Field(&r.OrgID, v.Required.Error("org_id is required")),
		v.Field(&r.TargetType, v.Required.Error("target_type is required")),
		v.Field(&r.TargetID, v.Required.Error("target_id is required")),
		v.Field(&r.UserID, v.Required.Error("user_id is required")),
		v.Field(&r.Title, v.Required.Error("title is required")),
	)
}

type UpdateStaffAllotmentRequest struct {
	UserID      *uuid.UUID `json:"user_id"`
	VenueID     *uuid.UUID `json:"venue_id"`
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	Status      *string    `json:"status"`
	StartAt     *time.Time `json:"start_at"`
	EndAt       *time.Time `json:"end_at"`
}

func (r *UpdateStaffAllotmentRequest) Validate() error {
	if r.UserID == nil && r.VenueID == nil && r.Title == nil && r.Description == nil &&
		r.Status == nil && r.StartAt == nil && r.EndAt == nil {
		return fmt.Errorf("at least one field is required")
	}
	if r.Title != nil && strings.TrimSpace(*r.Title) == "" {
		return fmt.Errorf("title cannot be empty")
	}
	return nil
}
