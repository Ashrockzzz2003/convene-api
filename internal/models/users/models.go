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

type MoneyDTO struct {
	Payments      int64 `json:"payments"`
	Amount        int64 `json:"amount"`
	GST           int64 `json:"gst"`
	AmountWithGST int64 `json:"amount_with_gst"`
}

type PurposeRevenueDTO struct {
	Purpose string `json:"purpose"`
	MoneyDTO
}

type CategoryRevenueDTO struct {
	Category string `json:"category"`
	MoneyDTO
}

type RevenueReceiptDTO struct {
	Purpose       string    `json:"purpose"`
	Category      string    `json:"category"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Phone         *string   `json:"phone,omitempty"`
	TransactionID string    `json:"transaction_id"`
	Amount        int64     `json:"amount"`
	GST           int64     `json:"gst"`
	AmountWithGST int64     `json:"amount_with_gst"`
	PaidAt        time.Time `json:"paid_at"`
}

type RevenueDTO struct {
	Currency               string               `json:"currency"`
	Earned                 MoneyDTO             `json:"earned"`
	ByPurpose              []PurposeRevenueDTO  `json:"by_purpose"`
	RegistrationByCategory []CategoryRevenueDTO `json:"registration_by_category"`
	Receipts               []RevenueReceiptDTO  `json:"receipts"`
	Failed                 MoneyDTO             `json:"failed"`
}

type SyncReportDTO struct {
	Pending       int               `json:"pending"`
	Done          int               `json:"done"`
	Total         int               `json:"total"`
	Registrations []RegistrationDTO `json:"registrations"`
	Revenue       RevenueDTO        `json:"revenue"`
}
