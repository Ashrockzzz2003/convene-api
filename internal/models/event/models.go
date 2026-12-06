package eventmodels

import (
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"time"

	v "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

const (
	OrgSlugHall = "hall"

	EntryKindRegistered = "REGISTERED"
	EntryKindAdHoc      = "AD_HOC"

	TransportStatusNone     = "NONE"
	TransportStatusNew      = "NEW"
	TransportStatusAllotted = "ALLOTTED"

	AccommodationStateNotRequested = "NOT_REQUESTED"
	AccommodationStateRequested    = "REQUESTED"
	AccommodationStateAllotted     = "ALLOTTED"
)

type StaffAllotmentSummaryDTO struct {
	ID          uuid.UUID `json:"id"`
	OrgMemberID uuid.UUID `json:"org_member_id"`
	Title       string    `json:"title"`
	Description *string   `json:"description,omitempty"`
	Status      string    `json:"status"`
}

type StatusSummaryDTO struct {
	ID        uuid.UUID `json:"id"`
	Message   string    `json:"message"`
	Severity  string    `json:"severity"`
	CreatedAt time.Time `json:"created_at"`
}

type SpeakerTransportDTO struct {
	Status    string     `json:"status"`
	RequestID *uuid.UUID `json:"request_id,omitempty"`
}

type SpeakerAccommodationDTO struct {
	State      string     `json:"state"`
	PoolName   *string    `json:"pool_name,omitempty"`
	RoomNumber *string    `json:"room_number,omitempty"`
	CheckInAt  *time.Time `json:"check_in_at,omitempty"`
	CheckOutAt *time.Time `json:"check_out_at,omitempty"`
}

type SpeakerDTO struct {
	ID            uuid.UUID                `json:"id"`
	EventID       uuid.UUID                `json:"event_id"`
	UserID        uuid.UUID                `json:"user_id"`
	Name          string                   `json:"name"`
	Email         string                   `json:"email"`
	Title         *string                  `json:"title,omitempty"`
	Transport     SpeakerTransportDTO      `json:"transport"`
	Accommodation SpeakerAccommodationDTO  `json:"accommodation"`
	CreatedAt     time.Time                `json:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at"`
}

type RegistrationDTO struct {
	ID           uuid.UUID `json:"id"`
	EventID      uuid.UUID `json:"event_id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Organization *string   `json:"organization,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type EntryDTO struct {
	ID             uuid.UUID  `json:"id"`
	EventID        uuid.UUID  `json:"event_id"`
	Kind           string     `json:"kind"`
	RegistrationID *uuid.UUID `json:"registration_id,omitempty"`
	AttendeeName   string     `json:"attendee_name"`
	Email          *string    `json:"email,omitempty"`
	Organization   *string    `json:"organization,omitempty"`
	GateNote       *string    `json:"gate_note,omitempty"`
	EnteredBy      uuid.UUID  `json:"entered_by"`
	EnteredAt      time.Time  `json:"entered_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type EventDTO struct {
	ID              uuid.UUID                  `json:"id"`
	OrgID           uuid.UUID                  `json:"org_id"`
	VenueID         uuid.UUID                  `json:"venue_id"`
	VenueName       string                     `json:"venue_name"`
	Name            string                     `json:"name"`
	Description     string                     `json:"description"`
	StartAt         time.Time                  `json:"start_at"`
	EndAt           time.Time                  `json:"end_at"`
	PosterURL       *string                    `json:"poster_url,omitempty"`
	SpeakerCount    int                        `json:"speaker_count"`
	Speakers        []SpeakerDTO               `json:"speakers,omitempty"`
	StaffAllotments []StaffAllotmentSummaryDTO `json:"staff_allotments,omitempty"`
	LatestStatus    *StatusSummaryDTO          `json:"latest_status,omitempty"`
	CreatedAt       time.Time                  `json:"created_at"`
	UpdatedAt       time.Time                  `json:"updated_at"`
}

type ListEventsResponse struct {
	Events []EventDTO `json:"events"`
}

type ListSpeakersResponse struct {
	Speakers []SpeakerDTO `json:"speakers"`
}

type ListRegistrationsResponse struct {
	Registrations []RegistrationDTO `json:"registrations"`
}

type ListEntriesResponse struct {
	Entries []EntryDTO `json:"entries"`
}

func ParseEventID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid event id")
	}
	return id, nil
}

func ParseSpeakerID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid speaker id")
	}
	return id, nil
}

func ParseEntryID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid entry id")
	}
	return id, nil
}

func ParseRegistrationID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid registration id")
	}
	return id, nil
}

type ListEventsQuery struct {
	VenueID *uuid.UUID
}

func ParseListEventsQuery(q url.Values) (ListEventsQuery, error) {
	out := ListEventsQuery{}
	if raw := strings.TrimSpace(q.Get("venue_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return out, fmt.Errorf("invalid venue_id")
		}
		out.VenueID = &id
	}
	return out, nil
}

type CreateEventRequest struct {
	VenueID     uuid.UUID `json:"venue_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	StartAt     time.Time `json:"start_at"`
	EndAt       time.Time `json:"end_at"`
	PosterURL   *string   `json:"poster_url"`
}

func (r *CreateEventRequest) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.VenueID, v.Required.Error("venue_id is required")),
		v.Field(&r.Name, v.Required.Error("name is required")),
		v.Field(&r.StartAt, v.Required.Error("start_at is required")),
		v.Field(&r.EndAt, v.Required.Error("end_at is required")),
	); err != nil {
		return err
	}
	return validateEventWindow(r.StartAt, r.EndAt)
}

type UpdateEventRequest struct {
	VenueID     *uuid.UUID `json:"venue_id"`
	Name        *string    `json:"name"`
	Description *string    `json:"description"`
	StartAt     *time.Time `json:"start_at"`
	EndAt       *time.Time `json:"end_at"`
	PosterURL   *string    `json:"poster_url"`
}

func (r *UpdateEventRequest) Validate() error {
	if r.VenueID == nil && r.Name == nil && r.Description == nil &&
		r.StartAt == nil && r.EndAt == nil && r.PosterURL == nil {
		return fmt.Errorf("at least one field is required")
	}
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if r.StartAt != nil && r.EndAt != nil {
		return validateEventWindow(*r.StartAt, *r.EndAt)
	}
	return nil
}

type CreateSpeakerRequest struct {
	Name  string  `json:"name"`
	Email string  `json:"email"`
	Title *string `json:"title"`
}

func (r *CreateSpeakerRequest) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.Name, v.Required.Error("name is required")),
		v.Field(&r.Email, v.Required.Error("email is required")),
	); err != nil {
		return err
	}
	if _, err := mail.ParseAddress(strings.TrimSpace(r.Email)); err != nil {
		return fmt.Errorf("invalid email")
	}
	return nil
}

type UpdateSpeakerRequest struct {
	Name  *string `json:"name"`
	Email *string `json:"email"`
	Title *string `json:"title"`
}

func (r *UpdateSpeakerRequest) Validate() error {
	if r.Name == nil && r.Email == nil && r.Title == nil {
		return fmt.Errorf("at least one field is required")
	}
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if r.Email != nil {
		if strings.TrimSpace(*r.Email) == "" {
			return fmt.Errorf("email cannot be empty")
		}
		if _, err := mail.ParseAddress(strings.TrimSpace(*r.Email)); err != nil {
			return fmt.Errorf("invalid email")
		}
	}
	return nil
}

type CreateRegistrationRequest struct {
	Name         string  `json:"name"`
	Email        string  `json:"email"`
	Organization *string `json:"organization"`
}

func (r *CreateRegistrationRequest) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.Name, v.Required.Error("name is required")),
		v.Field(&r.Email, v.Required.Error("email is required")),
	); err != nil {
		return err
	}
	if _, err := mail.ParseAddress(strings.TrimSpace(r.Email)); err != nil {
		return fmt.Errorf("invalid email")
	}
	return nil
}

type UpdateRegistrationRequest struct {
	Name         *string `json:"name"`
	Email        *string `json:"email"`
	Organization *string `json:"organization"`
}

func (r *UpdateRegistrationRequest) Validate() error {
	if r.Name == nil && r.Email == nil && r.Organization == nil {
		return fmt.Errorf("at least one field is required")
	}
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if r.Email != nil {
		if strings.TrimSpace(*r.Email) == "" {
			return fmt.Errorf("email cannot be empty")
		}
		if _, err := mail.ParseAddress(strings.TrimSpace(*r.Email)); err != nil {
			return fmt.Errorf("invalid email")
		}
	}
	return nil
}

type CreateEntryRequest struct {
	Kind            string      `json:"kind"`
	RegistrationIDs []uuid.UUID `json:"registration_ids"`
	AttendeeName    string      `json:"attendee_name"`
	Email           *string     `json:"email"`
	Organization    *string     `json:"organization"`
	GateNote        *string     `json:"gate_note"`
}

func (r *CreateEntryRequest) Validate() error {
	kind := strings.ToUpper(strings.TrimSpace(r.Kind))
	switch kind {
	case EntryKindRegistered:
		if len(r.RegistrationIDs) == 0 {
			return fmt.Errorf("registration_ids is required for REGISTERED")
		}
		for _, id := range r.RegistrationIDs {
			if id == uuid.Nil {
				return fmt.Errorf("registration_ids contains an invalid id")
			}
		}
	case EntryKindAdHoc:
		if strings.TrimSpace(r.AttendeeName) == "" {
			return fmt.Errorf("attendee_name is required for AD_HOC")
		}
		if r.Email != nil && strings.TrimSpace(*r.Email) != "" {
			if _, err := mail.ParseAddress(strings.TrimSpace(*r.Email)); err != nil {
				return fmt.Errorf("invalid email")
			}
		}
	default:
		return fmt.Errorf("kind must be REGISTERED or AD_HOC")
	}
	r.Kind = kind
	return nil
}

type UpdateEntryRequest struct {
	AttendeeName *string `json:"attendee_name"`
	Email        *string `json:"email"`
	Organization *string `json:"organization"`
	GateNote     *string `json:"gate_note"`
}

func (r *UpdateEntryRequest) Validate() error {
	if r.AttendeeName == nil && r.Email == nil && r.Organization == nil && r.GateNote == nil {
		return fmt.Errorf("at least one field is required")
	}
	if r.AttendeeName != nil && strings.TrimSpace(*r.AttendeeName) == "" {
		return fmt.Errorf("attendee_name cannot be empty")
	}
	if r.Email != nil && strings.TrimSpace(*r.Email) != "" {
		if _, err := mail.ParseAddress(strings.TrimSpace(*r.Email)); err != nil {
			return fmt.Errorf("invalid email")
		}
	}
	return nil
}

func validateEventWindow(start, end time.Time) error {
	if start.IsZero() || end.IsZero() {
		return fmt.Errorf("start_at and end_at are required")
	}
	if !end.After(start) {
		return fmt.Errorf("end_at must be after start_at")
	}
	return nil
}
