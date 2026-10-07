package usersmodels

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	StatusPending = "pending"
	StatusDone    = "done"
)

type ListRegistrationsQuery struct {
	Q      string
	Status string
}

func ParseListRegistrationsQuery(values url.Values) (ListRegistrationsQuery, error) {
	q := ListRegistrationsQuery{Q: strings.TrimSpace(values.Get("q"))}
	status := strings.ToLower(strings.TrimSpace(values.Get("status")))
	switch status {
	case "", StatusPending, StatusDone:
		q.Status = status
		return q, nil
	default:
		return q, fmt.Errorf("status must be pending or done")
	}
}

type RegistrationStayDTO struct {
	AllotmentID uuid.UUID `json:"allotment_id"`
	RoomID      uuid.UUID `json:"room_id"`
	Status      string    `json:"status"`
	Source      string    `json:"source"`
	CheckInAt   time.Time `json:"check_in_at"`
	CheckOutAt  time.Time `json:"check_out_at"`
}

type RegistrationDTO struct {
	Email                      string               `json:"email"`
	Name                       string               `json:"name"`
	Phone                      *string              `json:"phone,omitempty"`
	Category                   string               `json:"category"`
	Status                     string               `json:"status"`
	RegistrationTransactionIDs []string             `json:"registration_transaction_ids"`
	Stay                       *RegistrationStayDTO `json:"stay,omitempty"`
}

type ListRegistrationsResponse struct {
	Registrations []RegistrationDTO `json:"registrations"`
}

type SyncReportDTO struct {
	Pending       int               `json:"pending"`
	Done          int               `json:"done"`
	Total         int               `json:"total"`
	Registrations []RegistrationDTO `json:"registrations"`
}
