package transportmodels

import (
	"encoding/json"
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	v "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

const (
	LegPickup = "pickup"
	LegDrop   = "drop"

	LegStatusScheduled = "SCHEDULED"
	LegStatusAllotted  = "ALLOTTED"
	LegStatusDone      = "DONE"
	LegStatusCancelled = "CANCELLED"

	DerivedOpen      = "OPEN"
	DerivedCompleted = "COMPLETED"
	DerivedCancelled = "CANCELLED"

	LocationAirport        = "AIRPORT"
	LocationRailwayStation = "RAILWAY_STATION"
	LocationGoogleMapsURL  = "GOOGLE_MAPS_URL"
	LocationAB3FrontDesk   = "AB3_FRONT_DESK"
	LocationAB2FrontDesk   = "AB2_FRONT_DESK"
	LocationCollege        = "COLLEGE"

	CabTypeCollege = "COLLEGE"
	CabTypePrivate = "PRIVATE"

	AudienceEndUser  = "END_USER"
	AudienceInvolved = "INVOLVED"

	ChangeIntentCancel     = "CANCEL"
	ChangeIntentReschedule = "RESCHEDULE"

	OrgSlugTransport = "transport"

	MaxTransportNotesRunes = 4000
)

type FleetDTO struct {
	RegistrationNumber string `json:"registration_number"`
	DriverName         string `json:"driver_name"`
	DriverContact      string `json:"driver_contact"`
	CarModel           string `json:"car_model"`
}

type ChangeRequestDTO struct {
	Intent           string           `json:"intent"`
	Message          string           `json:"message"`
	ProposedSchedule *ScheduleLegBody `json:"proposed_schedule,omitempty"`
	RequestedAt      time.Time        `json:"requested_at"`
}

type LegDTO struct {
	Status             string            `json:"status"`
	Location           string            `json:"location"`
	CampusLocation     string            `json:"campus_location"`
	MapsURL            *string           `json:"maps_url,omitempty"`
	ExpectedAt         time.Time         `json:"expected_at"`
	CabType            *string           `json:"cab_type,omitempty"`
	Fleet              *FleetDTO         `json:"fleet,omitempty"`
	DistanceKm         *float64          `json:"distance_km,omitempty"`
	CancellationReason *string           `json:"cancellation_reason,omitempty"`
	ChangeRequest      *ChangeRequestDTO `json:"change_request,omitempty"`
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
	ID              uuid.UUID  `json:"id"`
	OrgID           uuid.UUID  `json:"org_id"`
	DerivedStatus   string     `json:"derived_status"`
	RequesterUserID *uuid.UUID `json:"requester_user_id,omitempty"`
	GuestName       string     `json:"guest_name"`
	GuestEmail      string     `json:"guest_email"`
	// Type / ConferenceRole come from the staff user row matched by guest_email
	// (omitted when no user exists for that email).
	Type                string                `json:"type,omitempty"`
	ConferenceRole      *string               `json:"conference_role,omitempty"`
	Notes               *string               `json:"notes,omitempty"`
	Pickup              *LegDTO               `json:"pickup"`
	Drop                *LegDTO               `json:"drop"`
	StaffAllotments     []AllotmentSummaryDTO `json:"staff_allotments,omitempty"`
	LatestStatus        *StatusSummaryDTO     `json:"latest_status,omitempty"`
	ProvisionalPassword *string               `json:"provisional_password,omitempty"`
	CreatedAt           time.Time             `json:"created_at"`
	UpdatedAt           time.Time             `json:"updated_at"`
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
	Status string // derived: OPEN|COMPLETED|CANCELLED (legacy NEW|ALLOTTED|DONE|CANCELLED mapped)
}

func ParseListTransportQuery(q url.Values) (ListTransportQuery, error) {
	out := ListTransportQuery{
		Status: strings.ToUpper(strings.TrimSpace(q.Get("status"))),
	}
	if out.Status != "" {
		if err := validateListStatus(out.Status); err != nil {
			return out, err
		}
		out.Status = normalizeListStatus(out.Status)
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

type ScheduleLegBody struct {
	Location       string    `json:"location"`
	CampusLocation *string   `json:"campus_location"`
	MapsURL        *string   `json:"maps_url"`
	ExpectedAt     time.Time `json:"expected_at"`
}

func (r *ScheduleLegBody) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.Location, v.Required.Error("location is required")),
		v.Field(&r.ExpectedAt, v.Required.Error("expected_at is required")),
	); err != nil {
		return err
	}
	if err := validateLocation(r.Location); err != nil {
		return err
	}
	if strings.ToUpper(strings.TrimSpace(r.Location)) == LocationGoogleMapsURL {
		if r.MapsURL == nil || strings.TrimSpace(*r.MapsURL) == "" {
			return fmt.Errorf("maps_url is required for GOOGLE_MAPS_URL")
		}
	}
	if r.CampusLocation != nil && strings.TrimSpace(*r.CampusLocation) != "" {
		if err := validateCampusLocation(*r.CampusLocation); err != nil {
			return err
		}
	}
	return nil
}

// ValidateGuest rejects campus_location — guests always get COLLEGE on the server.
func (r *ScheduleLegBody) ValidateGuest() error {
	if err := r.Validate(); err != nil {
		return err
	}
	if r.CampusLocation != nil && strings.TrimSpace(*r.CampusLocation) != "" {
		return fmt.Errorf("campus_location cannot be set by guests")
	}
	return nil
}

type CreateTransportRequestBody struct {
	GuestName  string           `json:"guest_name"`
	GuestEmail string           `json:"guest_email"`
	Notes      *string          `json:"notes"`
	Pickup     *ScheduleLegBody `json:"pickup"`
	Drop       *ScheduleLegBody `json:"drop"`
}

func (r *CreateTransportRequestBody) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.GuestName, v.Required.Error("guest_name is required")),
	); err != nil {
		return err
	}
	if r.Pickup == nil && r.Drop == nil {
		return fmt.Errorf("at least one of pickup or drop is required")
	}
	if r.Pickup != nil {
		if err := r.Pickup.Validate(); err != nil {
			return fmt.Errorf("pickup: %w", err)
		}
	}
	if r.Drop != nil {
		if err := r.Drop.Validate(); err != nil {
			return fmt.Errorf("drop: %w", err)
		}
	}
	return nil
}

func (r *CreateTransportRequestBody) ValidateGuest() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.GuestName, v.Required.Error("guest_name is required")),
	); err != nil {
		return err
	}
	if r.Pickup == nil && r.Drop == nil {
		return fmt.Errorf("at least one of pickup or drop is required")
	}
	if r.Pickup != nil {
		if err := r.Pickup.ValidateGuest(); err != nil {
			return fmt.Errorf("pickup: %w", err)
		}
	}
	if r.Drop != nil {
		if err := r.Drop.ValidateGuest(); err != nil {
			return fmt.Errorf("drop: %w", err)
		}
	}
	return nil
}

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
	Leg                string `json:"leg"`
	CabType            string `json:"cab_type"`
	RegistrationNumber string `json:"registration_number"`
	DriverName         string `json:"driver_name"`
	DriverContact      string `json:"driver_contact"`
	CarModel           string `json:"car_model"`
}

func (r *AllotTransportRequest) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.Leg, v.Required.Error("leg is required")),
		v.Field(&r.CabType, v.Required.Error("cab_type is required")),
		v.Field(&r.RegistrationNumber, v.Required.Error("registration_number is required")),
		v.Field(&r.DriverName, v.Required.Error("driver_name is required")),
		v.Field(&r.DriverContact, v.Required.Error("driver_contact is required")),
		v.Field(&r.CarModel, v.Required.Error("car_model is required")),
	); err != nil {
		return err
	}
	if err := validateLeg(r.Leg); err != nil {
		return err
	}
	return validateCabType(r.CabType)
}

type PatchTransportRequest struct {
	Leg                string           `json:"leg"`
	Status             *string          `json:"status"`
	CancellationReason *string          `json:"cancellation_reason"`
	DistanceKm         *float64         `json:"distance_km"`
	Schedule           *ScheduleLegBody `json:"schedule"`
	Notes              *string          `json:"notes"`
}

func (r *PatchTransportRequest) HasNotes() bool {
	return r != nil && r.Notes != nil && strings.TrimSpace(*r.Notes) != ""
}

func (r *PatchTransportRequest) Validate() error {
	if err := validateLeg(r.Leg); err != nil {
		return err
	}
	if r.Status == nil && r.CancellationReason == nil && r.DistanceKm == nil && r.Schedule == nil && !r.HasNotes() {
		return fmt.Errorf("at least one of status, cancellation_reason, distance_km, schedule, or notes is required")
	}
	if r.Notes != nil {
		if n := strings.TrimSpace(*r.Notes); utf8.RuneCountInString(n) > MaxTransportNotesRunes {
			return fmt.Errorf("notes is too long")
		}
	}
	if r.Status != nil {
		if err := validateLegStatus(strings.ToUpper(strings.TrimSpace(*r.Status))); err != nil {
			return err
		}
	}
	if r.Schedule != nil {
		if err := r.Schedule.Validate(); err != nil {
			return fmt.Errorf("schedule: %w", err)
		}
	}
	return nil
}

type CreateChangeRequestBody struct {
	Leg              string           `json:"leg"`
	Intent           string           `json:"intent"`
	Message          string           `json:"message"`
	ProposedSchedule *ScheduleLegBody `json:"proposed_schedule"`
}

func (r *CreateChangeRequestBody) Validate() error {
	if err := validateLeg(r.Leg); err != nil {
		return err
	}
	intent := strings.ToUpper(strings.TrimSpace(r.Intent))
	switch intent {
	case ChangeIntentCancel:
		if strings.TrimSpace(r.Message) == "" {
			return fmt.Errorf("message is required when intent is CANCEL")
		}
	case ChangeIntentReschedule:
		if r.ProposedSchedule == nil {
			return fmt.Errorf("proposed_schedule is required when intent is RESCHEDULE")
		}
		if err := r.ProposedSchedule.ValidateGuest(); err != nil {
			return fmt.Errorf("proposed_schedule: %w", err)
		}
		if strings.TrimSpace(r.Message) == "" {
			return fmt.Errorf("message is required when intent is RESCHEDULE")
		}
	default:
		return fmt.Errorf("invalid intent (CANCEL|RESCHEDULE)")
	}
	r.Intent = intent
	return nil
}

func ParseChangeRequestLeg(q url.Values) (string, error) {
	leg := strings.TrimSpace(q.Get("leg"))
	if err := validateLeg(leg); err != nil {
		return "", err
	}
	return NormalizeLeg(leg), nil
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

func validateLeg(leg string) error {
	switch strings.ToLower(strings.TrimSpace(leg)) {
	case LegPickup, LegDrop:
		return nil
	default:
		return fmt.Errorf("invalid leg (pickup|drop)")
	}
}

func validateLegStatus(s string) error {
	switch s {
	case LegStatusScheduled, LegStatusAllotted, LegStatusDone, LegStatusCancelled:
		return nil
	default:
		return fmt.Errorf("invalid status")
	}
}

func validateListStatus(s string) error {
	switch s {
	case DerivedOpen, DerivedCompleted, DerivedCancelled,
		"NEW", "ALLOTTED", "DONE", "SCHEDULED":
		return nil
	default:
		return fmt.Errorf("invalid status")
	}
}

func normalizeListStatus(s string) string {
	switch s {
	case "NEW", "ALLOTTED", "SCHEDULED":
		return DerivedOpen
	case "DONE":
		return DerivedCompleted
	case DerivedOpen, DerivedCompleted, DerivedCancelled:
		return s
	default:
		return s
	}
}

func validateLocation(p string) error {
	switch strings.ToUpper(strings.TrimSpace(p)) {
	case LocationAirport, LocationRailwayStation, LocationGoogleMapsURL, LocationAB3FrontDesk, LocationAB2FrontDesk:
		return nil
	default:
		return fmt.Errorf("invalid location")
	}
}

func validateCampusLocation(p string) error {
	switch strings.ToUpper(strings.TrimSpace(p)) {
	case LocationCollege, LocationAB3FrontDesk, LocationAB2FrontDesk:
		return nil
	default:
		return fmt.Errorf("invalid campus_location (COLLEGE|AB3_FRONT_DESK|AB2_FRONT_DESK)")
	}
}

func validateCabType(c string) error {
	switch strings.ToUpper(strings.TrimSpace(c)) {
	case CabTypeCollege, CabTypePrivate:
		return nil
	default:
		return fmt.Errorf("invalid cab_type")
	}
}

func NormalizeLeg(leg string) string {
	return strings.ToLower(strings.TrimSpace(leg))
}

func NormalizeLocation(p string) string {
	return strings.ToUpper(strings.TrimSpace(p))
}

func NormalizeCabType(c string) string {
	return strings.ToUpper(strings.TrimSpace(c))
}

func DeriveStatus(pickupStatus, dropStatus *string) string {
	legs := compactLegStatuses(pickupStatus, dropStatus)
	if len(legs) == 0 {
		return DerivedCompleted
	}
	allCancelled := true
	for _, s := range legs {
		if s == LegStatusScheduled || s == LegStatusAllotted {
			return DerivedOpen
		}
		if s != LegStatusCancelled {
			allCancelled = false
		}
	}
	if allCancelled {
		return DerivedCancelled
	}
	return DerivedCompleted
}

func compactLegStatuses(statuses ...*string) []string {
	out := make([]string, 0, len(statuses))
	for _, s := range statuses {
		if s != nil {
			out = append(out, *s)
		}
	}
	return out
}
