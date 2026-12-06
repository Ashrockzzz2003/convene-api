package accommodationmodels

import (
	"fmt"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"

	v "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

const (
	OrgSlugAccommodation = "accommodation"

	RoomTypeSingle    = "SINGLE"
	RoomTypeTwin      = "TWIN"
	RoomTypeTriple    = "TRIPLE"
	RoomTypeDormitory = "DORMITORY"
	RoomTypeSuite     = "SUITE"

	GenderMale   = "MALE"
	GenderFemale = "FEMALE"

	AllotmentStatusPending   = "PENDING"
	AllotmentStatusConfirmed = "CONFIRMED"
	AllotmentStatusExpired   = "EXPIRED"

	AllotmentSourceStaff   = "STAFF"
	AllotmentSourcePartner = "PARTNER"

	PoolStatusReady       = "READY"
	PoolStatusFillingFast = "FILLING_FAST"
	PoolStatusFull        = "FULL"

	SelfStateNotRequested = "NOT_REQUESTED"
	SelfStateRequested    = "REQUESTED"
	SelfStateAllotted     = "ALLOTTED"

	RequestStatusRequested = "REQUESTED"
	RequestStatusCancelled = "CANCELLED"

	AmendmentTypeExtended            = "EXTENDED"
	AmendmentTypeUpgraded            = "UPGRADED"
	AmendmentTypeMoved               = "MOVED"
	AmendmentTypeShortened           = "SHORTENED"
	AmendmentTypeExtendedAndUpgraded = "EXTENDED_AND_UPGRADED"
	AmendmentTypeUpdated             = "UPDATED"

	AmendmentActorStaff   = "STAFF"
	AmendmentActorPartner = "PARTNER"
)

func NormalizeAmendmentType(raw string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case AmendmentTypeExtended:
		return AmendmentTypeExtended, nil
	case AmendmentTypeUpgraded:
		return AmendmentTypeUpgraded, nil
	case AmendmentTypeMoved:
		return AmendmentTypeMoved, nil
	case AmendmentTypeShortened:
		return AmendmentTypeShortened, nil
	case AmendmentTypeExtendedAndUpgraded:
		return AmendmentTypeExtendedAndUpgraded, nil
	case AmendmentTypeUpdated:
		return AmendmentTypeUpdated, nil
	default:
		return "", fmt.Errorf("amendment_type must be one of EXTENDED, UPGRADED, MOVED, SHORTENED, EXTENDED_AND_UPGRADED, UPDATED")
	}
}

// Conference stay window: nights of 1–7 Dec 2026. Checkout on the morning of
// the 8th is allowed; occupancy is half-open [check_in, check_out).
var (
	ConferenceStayStart = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	ConferenceStayEnd   = time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
)

// RoomCategory is the 4-attribute key the partner backend books against.
// Sharing is derived from room capacity (> 1) rather than stored.
type RoomCategory struct {
	Gender           string `json:"gender"`
	Sharing          bool   `json:"sharing"`
	AC               bool   `json:"ac"`
	AttachedBathroom bool   `json:"attached_bathroom"`
}

// AvailabilityQuery is a partial RoomCategory plus a required stay window.
// Nil category fields are wildcards and the response then contains one row per
// matching category combination.
type AvailabilityQuery struct {
	Gender           *string
	Sharing          *bool
	AC               *bool
	AttachedBathroom *bool
	CheckIn          time.Time
	CheckOut         time.Time
}

// ParseAvailabilityQuery reads gender/sharing/ac/attached_bathroom (optional)
// and required RFC 3339 check_in / check_out from a URL query string.
func ParseAvailabilityQuery(values url.Values) (AvailabilityQuery, error) {
	var q AvailabilityQuery
	if raw := strings.TrimSpace(values.Get("gender")); raw != "" {
		g, err := NormalizeGender(raw)
		if err != nil {
			return q, err
		}
		q.Gender = &g
	}
	var err error
	if q.Sharing, err = parseOptionalBool(values, "sharing"); err != nil {
		return q, err
	}
	if q.AC, err = parseOptionalBool(values, "ac"); err != nil {
		return q, err
	}
	if q.AttachedBathroom, err = parseOptionalBool(values, "attached_bathroom"); err != nil {
		return q, err
	}
	checkIn, err := parseRequiredRFC3339(values, "check_in")
	if err != nil {
		return q, err
	}
	checkOut, err := parseRequiredRFC3339(values, "check_out")
	if err != nil {
		return q, err
	}
	if err := ValidateStayWindow(checkIn, checkOut); err != nil {
		return q, err
	}
	q.CheckIn = checkIn
	q.CheckOut = checkOut
	return q, nil
}

func parseRequiredRFC3339(values url.Values, key string) (time.Time, error) {
	raw := strings.TrimSpace(values.Get(key))
	if raw == "" {
		return time.Time{}, fmt.Errorf("%s is required", key)
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s must be RFC 3339", key)
	}
	return t.UTC(), nil
}

func parseOptionalBool(values url.Values, key string) (*bool, error) {
	raw := strings.TrimSpace(values.Get(key))
	if raw == "" {
		return nil, nil
	}
	b, err := strconv.ParseBool(strings.ToLower(raw))
	if err != nil {
		return nil, fmt.Errorf("%s must be true or false", key)
	}
	return &b, nil
}

// NormalizeGender upper-cases and validates MALE|FEMALE.
func NormalizeGender(raw string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case GenderMale:
		return GenderMale, nil
	case GenderFemale:
		return GenderFemale, nil
	default:
		return "", fmt.Errorf("gender must be MALE or FEMALE")
	}
}

type AvailabilityDTO struct {
	Category      RoomCategory `json:"category"`
	RoomsMatching int          `json:"rooms_matching"`
	TotalBeds     int          `json:"total_beds"`
	OccupiedBeds  int          `json:"occupied_beds"`
	AvailableBeds int          `json:"available_beds"`
	Available     bool         `json:"available"`
}

type AvailabilityResponse struct {
	Categories []AvailabilityDTO `json:"categories"`
}

type PartnerPreferences struct {
	Sharing          *bool `json:"sharing"`
	AC               *bool `json:"ac"`
	AttachedBathroom *bool `json:"attached_bathroom"`
}

type PartnerAllocateRequest struct {
	GuestName                  string             `json:"guest_name"`
	GuestEmail                 string             `json:"guest_email"`
	GuestPhone                 *string            `json:"guest_phone"`
	Gender                     string             `json:"gender"`
	Preferences                PartnerPreferences `json:"preferences"`
	RegistrationTransactionIDs []string           `json:"registration_transaction_ids"`
	PartnerRef                 *string            `json:"partner_ref"`
	CheckInAt                  time.Time          `json:"check_in_at"`
	CheckOutAt                 time.Time          `json:"check_out_at"`
	Notes                      *string            `json:"notes"`
}

func (r *PartnerAllocateRequest) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.GuestName, v.Required.Error("guest_name is required")),
		v.Field(&r.GuestEmail, v.Required.Error("guest_email is required")),
		v.Field(&r.Gender, v.Required.Error("gender is required")),
		v.Field(&r.CheckInAt, v.Required.Error("check_in_at is required")),
		v.Field(&r.CheckOutAt, v.Required.Error("check_out_at is required")),
	); err != nil {
		return err
	}
	if _, err := mail.ParseAddress(strings.TrimSpace(r.GuestEmail)); err != nil {
		return fmt.Errorf("invalid guest_email")
	}
	if _, err := NormalizeGender(r.Gender); err != nil {
		return err
	}
	if r.Preferences.Sharing == nil {
		return fmt.Errorf("preferences.sharing is required")
	}
	if r.Preferences.AC == nil {
		return fmt.Errorf("preferences.ac is required")
	}
	if r.Preferences.AttachedBathroom == nil {
		return fmt.Errorf("preferences.attached_bathroom is required")
	}
	if len(r.RegistrationTransactionIDs) == 0 {
		return fmt.Errorf("registration_transaction_ids must contain at least one id")
	}
	for _, id := range r.RegistrationTransactionIDs {
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("registration_transaction_ids cannot contain blank entries")
		}
	}
	return ValidateStayWindow(r.CheckInAt, r.CheckOutAt)
}

// Category returns the normalized room category the request asks for.
// Call only after Validate.
func (r *PartnerAllocateRequest) Category() RoomCategory {
	gender, _ := NormalizeGender(r.Gender)
	return RoomCategory{
		Gender:           gender,
		Sharing:          r.Preferences.Sharing != nil && *r.Preferences.Sharing,
		AC:               r.Preferences.AC != nil && *r.Preferences.AC,
		AttachedBathroom: r.Preferences.AttachedBathroom != nil && *r.Preferences.AttachedBathroom,
	}
}

type PartnerVerifyRequest struct {
	TransactionID string     `json:"transaction_id"`
	Amount        *float64   `json:"amount"`
	PaidAt        *time.Time `json:"paid_at"`
}

func (r *PartnerVerifyRequest) Validate() error {
	if strings.TrimSpace(r.TransactionID) == "" {
		return fmt.Errorf("transaction_id is required")
	}
	if r.Amount != nil && *r.Amount < 0 {
		return fmt.Errorf("amount cannot be negative")
	}
	return nil
}

// PartnerUpdateAllocationRequest amends a confirmed (or pending) partner
// allocation in place — extending/shortening stay dates and/or upgrading the
// room category — without creating a duplicate booking or losing original
// payment metadata.
type PartnerUpdateAllocationRequest struct {
	CheckInAt       *time.Time          `json:"check_in_at"`
	CheckOutAt      *time.Time          `json:"check_out_at"`
	Preferences     *PartnerPreferences `json:"preferences"`
	Notes           *string             `json:"notes"`
	AmendmentType   *string             `json:"amendment_type"`
	AmendmentReason *string             `json:"amendment_reason"`
	TransactionID   *string             `json:"transaction_id"`
	Amount          *float64            `json:"amount"`
}

func (r *PartnerUpdateAllocationRequest) Validate() error {
	if r.CheckInAt == nil && r.CheckOutAt == nil && r.Preferences == nil && r.Notes == nil {
		return fmt.Errorf("at least one of check_in_at, check_out_at, preferences, or notes is required")
	}
	if r.Preferences != nil {
		if r.Preferences.Sharing == nil {
			return fmt.Errorf("preferences.sharing is required")
		}
		if r.Preferences.AC == nil {
			return fmt.Errorf("preferences.ac is required")
		}
		if r.Preferences.AttachedBathroom == nil {
			return fmt.Errorf("preferences.attached_bathroom is required")
		}
	}
	if r.AmendmentType != nil && strings.TrimSpace(*r.AmendmentType) != "" {
		if _, err := NormalizeAmendmentType(*r.AmendmentType); err != nil {
			return err
		}
	}
	if r.Amount != nil && *r.Amount < 0 {
		return fmt.Errorf("amount cannot be negative")
	}
	return nil
}

type PartnerAllocationRoomDTO struct {
	ID           uuid.UUID    `json:"id"`
	PoolID       uuid.UUID    `json:"pool_id"`
	PoolName     string       `json:"pool_name"`
	PoolLocation string       `json:"pool_location"`
	Number       string       `json:"number"`
	Floor        string       `json:"floor"`
	Capacity     int          `json:"capacity"`
	Category     RoomCategory `json:"category"`
}

type PartnerAllocationGuestDTO struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
	Email  string    `json:"email"`
	Phone  *string   `json:"phone,omitempty"`
	Gender *string   `json:"gender,omitempty"`
}

type PartnerPaymentDTO struct {
	TransactionID string     `json:"transaction_id"`
	Amount        *float64   `json:"amount,omitempty"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
}

type PartnerAllocationDTO struct {
	ID                         uuid.UUID                 `json:"id"`
	Status                     string                    `json:"status"`
	Source                     string                    `json:"source"`
	Room                       PartnerAllocationRoomDTO  `json:"room"`
	Guest                      PartnerAllocationGuestDTO `json:"guest"`
	RegistrationTransactionIDs []string                  `json:"registration_transaction_ids"`
	PartnerRef                 *string                   `json:"partner_ref,omitempty"`
	Payment                    *PartnerPaymentDTO        `json:"payment,omitempty"`
	Notes                      *string                   `json:"notes,omitempty"`
	CheckInAt                  time.Time                 `json:"check_in_at"`
	CheckOutAt                 time.Time                 `json:"check_out_at"`
	ExpiresAt                  *time.Time                `json:"expires_at,omitempty"`
	ConfirmedAt                *time.Time                `json:"confirmed_at,omitempty"`
	AllottedAt                 time.Time                 `json:"allotted_at"`
	UpdatedAt                  time.Time                 `json:"updated_at"`
	ProvisionalPassword        *string                   `json:"provisional_password,omitempty"`
	LatestAmendment            *AllotmentAmendmentDTO    `json:"latest_amendment,omitempty"`
	Amendments                 []AllotmentAmendmentDTO   `json:"amendments,omitempty"`
}

type PartnerAllocationsResponse struct {
	Allocations []PartnerAllocationDTO `json:"allocations"`
}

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

type AllotmentAmendmentDTO struct {
	ID             uuid.UUID  `json:"id"`
	Type           string     `json:"type"`
	Reason         *string    `json:"reason,omitempty"`
	Message        string     `json:"message"`
	FromRoomID     uuid.UUID  `json:"from_room_id"`
	FromRoomNumber string     `json:"from_room_number"`
	ToRoomID       uuid.UUID  `json:"to_room_id"`
	ToRoomNumber   string     `json:"to_room_number"`
	FromCheckInAt  time.Time  `json:"from_check_in_at"`
	ToCheckInAt    time.Time  `json:"to_check_in_at"`
	FromCheckOutAt time.Time  `json:"from_check_out_at"`
	ToCheckOutAt   time.Time  `json:"to_check_out_at"`
	TransactionID  *string    `json:"transaction_id,omitempty"`
	Amount         *float64   `json:"amount,omitempty"`
	ActorType      string     `json:"actor_type"`
	ActorUserID    *uuid.UUID `json:"actor_user_id,omitempty"`
	ActorName      string     `json:"actor_name,omitempty"`
	ActorEmail     string     `json:"actor_email,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type BedAllotmentDTO struct {
	ID                         uuid.UUID               `json:"id"`
	RoomID                     uuid.UUID               `json:"room_id"`
	UserID                     uuid.UUID               `json:"user_id"`
	GuestName                  string                  `json:"guest_name"`
	GuestEmail                 string                  `json:"guest_email"`
	GuestPhone                 *string                 `json:"guest_phone,omitempty"`
	GuestGender                *string                 `json:"guest_gender,omitempty"`
	Status                     string                  `json:"status"`
	Source                     string                  `json:"source"`
	PartnerRef                 *string                 `json:"partner_ref,omitempty"`
	RegistrationTransactionIDs []string                `json:"registration_transaction_ids"`
	PaymentTransactionID       *string                 `json:"payment_transaction_id,omitempty"`
	PaymentAmount              *float64                `json:"payment_amount,omitempty"`
	PaidAt                     *time.Time              `json:"paid_at,omitempty"`
	Notes                      *string                 `json:"notes,omitempty"`
	CheckInAt                  time.Time               `json:"check_in_at"`
	CheckOutAt                 time.Time               `json:"check_out_at"`
	ExpiresAt                  *time.Time              `json:"expires_at,omitempty"`
	ConfirmedAt                *time.Time              `json:"confirmed_at,omitempty"`
	AllottedAt                 time.Time               `json:"allotted_at"`
	UpdatedAt                  time.Time               `json:"updated_at"`
	ProvisionalPassword        *string                 `json:"provisional_password,omitempty"`
	LatestAmendment            *AllotmentAmendmentDTO  `json:"latest_amendment,omitempty"`
	Amendments                 []AllotmentAmendmentDTO `json:"amendments,omitempty"`
}

type RoomDTO struct {
	ID               uuid.UUID                  `json:"id"`
	PoolID           uuid.UUID                  `json:"pool_id"`
	Number           string                     `json:"number"`
	Floor            string                     `json:"floor"`
	RoomType         string                     `json:"room_type"`
	Capacity         int                        `json:"capacity"`
	Gender           string                     `json:"gender"`
	AC               bool                       `json:"ac"`
	AttachedBathroom bool                       `json:"attached_bathroom"`
	Sharing          bool                       `json:"sharing"`
	Notes            *string                    `json:"notes,omitempty"`
	AvailableBeds    int                        `json:"available_beds"`
	Allotments       []BedAllotmentDTO          `json:"allotments"`
	LatestStatus     *StatusSummaryDTO          `json:"latest_status,omitempty"`
	StaffAllotments  []StaffAllotmentSummaryDTO `json:"staff_allotments,omitempty"`
	CreatedAt        time.Time                  `json:"created_at"`
	UpdatedAt        time.Time                  `json:"updated_at"`
}

type PoolDTO struct {
	ID              uuid.UUID                  `json:"id"`
	OrgID           uuid.UUID                  `json:"org_id"`
	Name            string                     `json:"name"`
	Location        string                     `json:"location"`
	Status          string                     `json:"status"`
	Capacity        int                        `json:"capacity"`
	AllottedCount   int                        `json:"allotted_count"`
	LatestStatus    *StatusSummaryDTO          `json:"latest_status,omitempty"`
	Rooms           []RoomDTO                  `json:"rooms"`
	StaffAllotments []StaffAllotmentSummaryDTO `json:"staff_allotments,omitempty"`
	CreatedAt       time.Time                  `json:"created_at"`
	UpdatedAt       time.Time                  `json:"updated_at"`
}

type ListPoolsResponse struct {
	Pools []PoolDTO `json:"pools"`
}

type ComplimentaryStayDTO struct {
	CheckInAt  time.Time `json:"check_in_at"`
	CheckOutAt time.Time `json:"check_out_at"`
}

type AssignCandidateDTO struct {
	Email             string                `json:"email"`
	Name              string                `json:"name"`
	Category          string                `json:"category"`
	ComplimentaryStay *ComplimentaryStayDTO `json:"complimentary_stay,omitempty"`
}

type AssignCandidatesResponse struct {
	Candidates []AssignCandidateDTO `json:"candidates"`
}

type SelfStatusDTO struct {
	State       string     `json:"state"`
	PoolName    *string    `json:"pool_name,omitempty"`
	RoomNumber  *string    `json:"room_number,omitempty"`
	AllotmentID *uuid.UUID `json:"allotment_id,omitempty"`
	CheckInAt   *time.Time `json:"check_in_at,omitempty"`
	CheckOutAt  *time.Time `json:"check_out_at,omitempty"`
}

func ParsePoolID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid pool id")
	}
	return id, nil
}

func ParseRoomID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid room id")
	}
	return id, nil
}

func ParseAllotmentID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid allotment id")
	}
	return id, nil
}

// ParsePartnerGuestEmail reads ?email= from a partner lookup. Required, must
// parse as an address; the returned value is not yet normalized.
func ParsePartnerGuestEmail(values url.Values) (string, error) {
	raw := strings.TrimSpace(values.Get("email"))
	if raw == "" {
		return "", fmt.Errorf("email is required")
	}
	if _, err := mail.ParseAddress(raw); err != nil {
		return "", fmt.Errorf("invalid email")
	}
	return raw, nil
}

type CreatePoolRequest struct {
	Name     string `json:"name"`
	Location string `json:"location"`
}

func (r *CreatePoolRequest) Validate() error {
	return v.ValidateStruct(
		r,
		v.Field(&r.Name, v.Required.Error("name is required")),
		v.Field(&r.Location, v.Required.Error("location is required")),
	)
}

type UpdatePoolRequest struct {
	Name     *string `json:"name"`
	Location *string `json:"location"`
}

func (r *UpdatePoolRequest) Validate() error {
	if r.Name == nil && r.Location == nil {
		return fmt.Errorf("at least one field is required")
	}
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if r.Location != nil && strings.TrimSpace(*r.Location) == "" {
		return fmt.Errorf("location cannot be empty")
	}
	return nil
}

type CreateRoomRequest struct {
	Number           string  `json:"number"`
	Floor            string  `json:"floor"`
	RoomType         string  `json:"room_type"`
	Capacity         int     `json:"capacity"`
	Gender           string  `json:"gender"`
	AC               *bool   `json:"ac"`
	AttachedBathroom *bool   `json:"attached_bathroom"`
	Notes            *string `json:"notes"`
}

func (r *CreateRoomRequest) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.Number, v.Required.Error("number is required")),
		v.Field(&r.Floor, v.Required.Error("floor is required")),
		v.Field(&r.RoomType, v.Required.Error("room_type is required")),
		v.Field(&r.Capacity, v.Required.Error("capacity is required"), v.Min(1).Error("capacity must be at least 1")),
		v.Field(&r.Gender, v.Required.Error("gender is required")),
	); err != nil {
		return err
	}
	if err := validateRoomType(r.RoomType); err != nil {
		return err
	}
	_, err := NormalizeGender(r.Gender)
	return err
}

type UpdateRoomRequest struct {
	Number           *string `json:"number"`
	Floor            *string `json:"floor"`
	RoomType         *string `json:"room_type"`
	Capacity         *int    `json:"capacity"`
	Gender           *string `json:"gender"`
	AC               *bool   `json:"ac"`
	AttachedBathroom *bool   `json:"attached_bathroom"`
	Notes            *string `json:"notes"`
}

func (r *UpdateRoomRequest) Validate() error {
	if r.Number == nil && r.Floor == nil && r.RoomType == nil && r.Capacity == nil &&
		r.Gender == nil && r.AC == nil && r.AttachedBathroom == nil && r.Notes == nil {
		return fmt.Errorf("at least one field is required")
	}
	if r.Number != nil && strings.TrimSpace(*r.Number) == "" {
		return fmt.Errorf("number cannot be empty")
	}
	if r.Floor != nil && strings.TrimSpace(*r.Floor) == "" {
		return fmt.Errorf("floor cannot be empty")
	}
	if r.RoomType != nil {
		if err := validateRoomType(*r.RoomType); err != nil {
			return err
		}
	}
	if r.Capacity != nil && *r.Capacity < 1 {
		return fmt.Errorf("capacity must be at least 1")
	}
	if r.Gender != nil {
		if _, err := NormalizeGender(*r.Gender); err != nil {
			return err
		}
	}
	return nil
}

type MoveRoomRequest struct {
	PoolID uuid.UUID `json:"pool_id"`
}

func (r *MoveRoomRequest) Validate() error {
	if r.PoolID == uuid.Nil {
		return fmt.Errorf("pool_id is required")
	}
	return nil
}

type CreateBedAllotmentRequest struct {
	GuestName  string    `json:"guest_name"`
	GuestEmail string    `json:"guest_email"`
	Notes      *string   `json:"notes"`
	CheckInAt  time.Time `json:"check_in_at"`
	CheckOutAt time.Time `json:"check_out_at"`
}

func (r *CreateBedAllotmentRequest) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.GuestName, v.Required.Error("guest_name is required")),
		v.Field(&r.GuestEmail, v.Required.Error("guest_email is required")),
		v.Field(&r.CheckInAt, v.Required.Error("check_in_at is required")),
		v.Field(&r.CheckOutAt, v.Required.Error("check_out_at is required")),
	); err != nil {
		return err
	}
	if _, err := mail.ParseAddress(strings.TrimSpace(r.GuestEmail)); err != nil {
		return fmt.Errorf("invalid guest_email")
	}
	return ValidateStayWindow(r.CheckInAt, r.CheckOutAt)
}

type UpdateBedAllotmentRequest struct {
	RoomID          *uuid.UUID `json:"room_id"`
	Notes           *string    `json:"notes"`
	CheckInAt       *time.Time `json:"check_in_at"`
	CheckOutAt      *time.Time `json:"check_out_at"`
	AmendmentType   *string    `json:"amendment_type"`
	AmendmentReason *string    `json:"amendment_reason"`
}

func (r *UpdateBedAllotmentRequest) Validate() error {
	if r.RoomID == nil && r.Notes == nil && r.CheckInAt == nil && r.CheckOutAt == nil && r.AmendmentType == nil {
		return fmt.Errorf("at least one field is required")
	}
	if r.RoomID != nil && *r.RoomID == uuid.Nil {
		return fmt.Errorf("room_id cannot be empty")
	}
	if r.AmendmentType != nil && strings.TrimSpace(*r.AmendmentType) != "" {
		if _, err := NormalizeAmendmentType(*r.AmendmentType); err != nil {
			return err
		}
	}
	return nil
}

type CreateStayRequestBody struct {
	CheckInAt  time.Time `json:"check_in_at"`
	CheckOutAt time.Time `json:"check_out_at"`
}

func (r *CreateStayRequestBody) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.CheckInAt, v.Required.Error("check_in_at is required")),
		v.Field(&r.CheckOutAt, v.Required.Error("check_out_at is required")),
	); err != nil {
		return err
	}
	return ValidateStayWindow(r.CheckInAt, r.CheckOutAt)
}

func ValidateStayWindow(checkIn, checkOut time.Time) error {
	if checkIn.IsZero() || checkOut.IsZero() {
		return fmt.Errorf("check_in_at and check_out_at are required")
	}
	checkIn = checkIn.UTC()
	checkOut = checkOut.UTC()
	if !checkOut.After(checkIn) {
		return fmt.Errorf("check_out_at must be after check_in_at")
	}
	if checkIn.Before(ConferenceStayStart) || checkOut.After(ConferenceStayEnd) {
		return fmt.Errorf("stay must fall within 2026-12-01T00:00:00Z and 2026-12-08T00:00:00Z")
	}
	return nil
}

// StaysOverlap is the hotel-standard half-open rule: [aIn, aOut) overlaps
// [bIn, bOut) when aIn < bOut AND aOut > bIn.
func StaysOverlap(aIn, aOut, bIn, bOut time.Time) bool {
	return aIn.Before(bOut) && aOut.After(bIn)
}

func validateRoomType(t string) error {
	switch strings.ToUpper(strings.TrimSpace(t)) {
	case RoomTypeSingle, RoomTypeTwin, RoomTypeTriple, RoomTypeDormitory, RoomTypeSuite:
		return nil
	default:
		return fmt.Errorf("invalid room_type")
	}
}
