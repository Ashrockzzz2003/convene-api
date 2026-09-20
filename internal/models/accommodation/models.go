package accommodationmodels

import (
	"fmt"
	"net/mail"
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

	PoolStatusReady       = "READY"
	PoolStatusFillingFast = "FILLING_FAST"
	PoolStatusFull        = "FULL"

	SelfStateNotRequested = "NOT_REQUESTED"
	SelfStateRequested    = "REQUESTED"
	SelfStateAllotted     = "ALLOTTED"

	RequestStatusRequested = "REQUESTED"
	RequestStatusCancelled = "CANCELLED"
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

type BedAllotmentDTO struct {
	ID                  uuid.UUID `json:"id"`
	RoomID              uuid.UUID `json:"room_id"`
	UserID              uuid.UUID `json:"user_id"`
	GuestName           string    `json:"guest_name"`
	GuestEmail          string    `json:"guest_email"`
	Notes               *string   `json:"notes,omitempty"`
	CheckInAt           time.Time `json:"check_in_at"`
	CheckOutAt          time.Time `json:"check_out_at"`
	AllottedAt          time.Time `json:"allotted_at"`
	ProvisionalPassword *string   `json:"provisional_password,omitempty"`
}

type RoomDTO struct {
	ID              uuid.UUID                  `json:"id"`
	PoolID          uuid.UUID                  `json:"pool_id"`
	Number          string                     `json:"number"`
	Floor           string                     `json:"floor"`
	RoomType        string                     `json:"room_type"`
	Capacity        int                        `json:"capacity"`
	Notes           *string                    `json:"notes,omitempty"`
	AvailableBeds   int                        `json:"available_beds"`
	Allotments      []BedAllotmentDTO          `json:"allotments"`
	LatestStatus    *StatusSummaryDTO          `json:"latest_status,omitempty"`
	StaffAllotments []StaffAllotmentSummaryDTO `json:"staff_allotments,omitempty"`
	CreatedAt       time.Time                  `json:"created_at"`
	UpdatedAt       time.Time                  `json:"updated_at"`
}

type PoolDTO struct {
	ID              uuid.UUID                 `json:"id"`
	OrgID           uuid.UUID                 `json:"org_id"`
	Name            string                    `json:"name"`
	Location        string                    `json:"location"`
	Status          string                    `json:"status"`
	Capacity        int                       `json:"capacity"`
	AllottedCount   int                       `json:"allotted_count"`
	LatestStatus    *StatusSummaryDTO         `json:"latest_status,omitempty"`
	Rooms           []RoomDTO                 `json:"rooms"`
	StaffAllotments []StaffAllotmentSummaryDTO `json:"staff_allotments,omitempty"`
	CreatedAt       time.Time                 `json:"created_at"`
	UpdatedAt       time.Time                 `json:"updated_at"`
}

type ListPoolsResponse struct {
	Pools []PoolDTO `json:"pools"`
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
	Number   string  `json:"number"`
	Floor    string  `json:"floor"`
	RoomType string  `json:"room_type"`
	Capacity int     `json:"capacity"`
	Notes    *string `json:"notes"`
}

func (r *CreateRoomRequest) Validate() error {
	if err := v.ValidateStruct(
		r,
		v.Field(&r.Number, v.Required.Error("number is required")),
		v.Field(&r.Floor, v.Required.Error("floor is required")),
		v.Field(&r.RoomType, v.Required.Error("room_type is required")),
		v.Field(&r.Capacity, v.Required.Error("capacity is required"), v.Min(1).Error("capacity must be at least 1")),
	); err != nil {
		return err
	}
	return validateRoomType(r.RoomType)
}

type UpdateRoomRequest struct {
	Number   *string `json:"number"`
	Floor    *string `json:"floor"`
	RoomType *string `json:"room_type"`
	Capacity *int    `json:"capacity"`
	Notes    *string `json:"notes"`
}

func (r *UpdateRoomRequest) Validate() error {
	if r.Number == nil && r.Floor == nil && r.RoomType == nil && r.Capacity == nil && r.Notes == nil {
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
	return validateStayWindow(r.CheckInAt, r.CheckOutAt)
}

type UpdateBedAllotmentRequest struct {
	Notes      *string    `json:"notes"`
	CheckInAt  *time.Time `json:"check_in_at"`
	CheckOutAt *time.Time `json:"check_out_at"`
}

func (r *UpdateBedAllotmentRequest) Validate() error {
	if r.Notes == nil && r.CheckInAt == nil && r.CheckOutAt == nil {
		return fmt.Errorf("at least one field is required")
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
	return validateStayWindow(r.CheckInAt, r.CheckOutAt)
}

func validateStayWindow(checkIn, checkOut time.Time) error {
	if checkIn.IsZero() || checkOut.IsZero() {
		return fmt.Errorf("check_in_at and check_out_at are required")
	}
	if !checkOut.After(checkIn) {
		return fmt.Errorf("check_out_at must be after check_in_at")
	}
	return nil
}

func validateRoomType(t string) error {
	switch strings.ToUpper(strings.TrimSpace(t)) {
	case RoomTypeSingle, RoomTypeTwin, RoomTypeTriple, RoomTypeDormitory, RoomTypeSuite:
		return nil
	default:
		return fmt.Errorf("invalid room_type")
	}
}
