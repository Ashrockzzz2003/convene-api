package transportmodels

import (
	"encoding/json"
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"time"

	v "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

const (
	StatusNew       = "NEW"
	StatusAllotted  = "ALLOTTED"
	StatusDone      = "DONE"
	StatusCancelled = "CANCELLED"

	PickupAirport        = "AIRPORT"
	PickupRailwayStation = "RAILWAY_STATION"
	PickupGoogleMapsURL  = "GOOGLE_MAPS_URL"

	AudienceEndUser  = "END_USER"
	AudienceInvolved = "INVOLVED"

	OrgSlugTransport = "transport"
)

type FleetDTO struct {
	RegistrationNumber string `json:"registration_number"`
	DriverName         string `json:"driver_name"`
	DriverContact      string `json:"driver_contact"`
	CarModel           string `json:"car_model"`
}

type AllotmentSummaryDTO struct {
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

type TransportRequestDTO struct {
	ID                   uuid.UUID             `json:"id"`
	OrgID                uuid.UUID             `json:"org_id"`
	Status               string                `json:"status"`
	RequesterUserID      *uuid.UUID            `json:"requester_user_id,omitempty"`
	GuestName            string                `json:"guest_name"`
	GuestEmail           string                `json:"guest_email"`
	Notes                *string               `json:"notes,omitempty"`
	PickupLocation       string                `json:"pickup_location"`
	PickupMapsURL        *string               `json:"pickup_maps_url,omitempty"`
	ExpectedAt           time.Time             `json:"expected_at"`
	Fleet                *FleetDTO             `json:"fleet,omitempty"`
	CancellationReason   *string               `json:"cancellation_reason,omitempty"`
	StaffAllotments      []AllotmentSummaryDTO `json:"staff_allotments,omitempty"`
	LatestStatus         *StatusSummaryDTO     `json:"latest_status,omitempty"`
	ProvisionalPassword  *string               `json:"provisional_password,omitempty"`
	CreatedAt            time.Time             `json:"created_at"`
	UpdatedAt            time.Time             `json:"updated_at"`
}

type ListTransportRequestsResponse struct {
	Requests []TransportRequestDTO `json:"requests"`
}

type TransportNotificationDTO struct {
	ID        uuid.UUID       `json:"id"`
	RequestID uuid.UUID       `json:"request_id"`
	Audience  string          `json:"audience"`
	Subject   *string         `json:"subject,omitempty"`
	Message   string          `json:"message"`
	Extras    json.RawMessage `json:"extras,omitempty"`
	SentBy    uuid.UUID       `json:"sent_by"`
	SentAt    time.Time       `json:"sent_at"`
}

type ListTransportNotificationsResponse struct {
	Notifications []TransportNotificationDTO `json:"notifications"`
}

func ParseTransportRequestID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid transport request id")
	}
	return id, nil
}

type ListTransportQuery struct {
	OrgID  *uuid.UUID
	Status string
}

func ParseListTransportQuery(q url.Values) (ListTransportQuery, error) {
	out := ListTransportQuery{
		Status: strings.ToUpper(strings.TrimSpace(q.Get("status"))),
	}
	if out.Status != "" {
		if err := validateStatus(out.Status); err != nil {
			return out, err
		}
	}
	if raw := strings.TrimSpace(q.Get("org_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return out, fmt.Errorf("invalid org_id")
		}
		out.OrgID = &id
	}
	return out, nil
}

type CreateTransportRequestBody struct {
	GuestName      string    `json:"guest_name"`
	GuestEmail     string    `json:"guest_email"`
	Notes          *string   `json:"notes"`
	PickupLocation string    `json:"pickup_location"`
	PickupMapsURL  *string   `json:"pickup_maps_url"`
	ExpectedAt     time.Time `json:"expected_at"`
}

func (r *CreateTransportRequestBody) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.GuestName, v.Required.Error("guest_name is required")),
		v.Field(&r.PickupLocation, v.Required.Error("pickup_location is required")),
		v.Field(&r.ExpectedAt, v.Required.Error("expected_at is required")),
	); err != nil {
		return err
	}
	if err := validatePickup(r.PickupLocation); err != nil {
		return err
	}
	if strings.ToUpper(r.PickupLocation) == PickupGoogleMapsURL {
		if r.PickupMapsURL == nil || strings.TrimSpace(*r.PickupMapsURL) == "" {
			return fmt.Errorf("pickup_maps_url is required for GOOGLE_MAPS_URL")
		}
	}
	return nil
}

// ValidateDeskCreate requires guest_email (desk booking for someone else).
func (r *CreateTransportRequestBody) ValidateDeskCreate() error {
	if err := r.Validate(); err != nil {
		return err
	}
	email := strings.TrimSpace(r.GuestEmail)
	if email == "" {
		return fmt.Errorf("guest_email is required")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return fmt.Errorf("invalid guest_email")
	}
	return nil
}

type AllotTransportRequest struct {
	RegistrationNumber string `json:"registration_number"`
	DriverName         string `json:"driver_name"`
	DriverContact      string `json:"driver_contact"`
	CarModel           string `json:"car_model"`
}

func (r *AllotTransportRequest) Validate() error {
	return v.ValidateStruct(
		r,
		v.Field(&r.RegistrationNumber, v.Required.Error("registration_number is required")),
		v.Field(&r.DriverName, v.Required.Error("driver_name is required")),
		v.Field(&r.DriverContact, v.Required.Error("driver_contact is required")),
		v.Field(&r.CarModel, v.Required.Error("car_model is required")),
	)
}

type PatchTransportRequest struct {
	Status             *string `json:"status"`
	CancellationReason *string `json:"cancellation_reason"`
}

func (r *PatchTransportRequest) Validate() error {
	if r.Status == nil && r.CancellationReason == nil {
		return fmt.Errorf("at least one field is required")
	}
	if r.Status != nil {
		if err := validateStatus(strings.ToUpper(strings.TrimSpace(*r.Status))); err != nil {
			return err
		}
	}
	return nil
}

type CreateTransportNotificationRequest struct {
	Audience string          `json:"audience"`
	Subject  *string         `json:"subject"`
	Message  string          `json:"message"`
	Extras   json.RawMessage `json:"extras"`
}

func (r *CreateTransportNotificationRequest) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.Audience, v.Required.Error("audience is required")),
		v.Field(&r.Message, v.Required.Error("message is required")),
	); err != nil {
		return err
	}
	switch strings.ToUpper(strings.TrimSpace(r.Audience)) {
	case AudienceEndUser, AudienceInvolved:
		return nil
	default:
		return fmt.Errorf("invalid audience")
	}
}

func validateStatus(s string) error {
	switch s {
	case StatusNew, StatusAllotted, StatusDone, StatusCancelled:
		return nil
	default:
		return fmt.Errorf("invalid status")
	}
}

func validatePickup(p string) error {
	switch strings.ToUpper(strings.TrimSpace(p)) {
	case PickupAirport, PickupRailwayStation, PickupGoogleMapsURL:
		return nil
	default:
		return fmt.Errorf("invalid pickup_location")
	}
}
