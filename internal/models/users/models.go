package usersmodels

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	StatusPending = "pending"
	StatusDone    = "done"

	OrgSlugRegistration = "registration"

	PermRegistrationRead   = "registration.read"
	PermRegistrationDetail = "registration.detail"
	PermRegistrationSync   = "registration.sync"
	PermRegistrationDesk   = "registration.desk"
)

type ListRegistrationsQuery struct {
	Q         string
	Status    string
	Present   *bool
	KitIssued *bool
	Mentee    *bool
}

type ListMenteesQuery struct {
	Q string
}

func ParseListRegistrationsQuery(values url.Values) (ListRegistrationsQuery, error) {
	q := ListRegistrationsQuery{Q: strings.TrimSpace(values.Get("q"))}
	status := strings.ToLower(strings.TrimSpace(values.Get("status")))
	switch status {
	case "", StatusPending, StatusDone:
		q.Status = status
	default:
		return q, fmt.Errorf("status must be pending or done")
	}
	present, err := parseOptionalBool(values.Get("present"), "present")
	if err != nil {
		return q, err
	}
	kit, err := parseOptionalBool(values.Get("kit_issued"), "kit_issued")
	if err != nil {
		return q, err
	}
	q.Present = present
	q.KitIssued = kit
	mentee, err := parseOptionalBool(values.Get("mentee"), "mentee")
	if err != nil {
		return q, err
	}
	q.Mentee = mentee
	return q, nil
}

func ParseListMenteesQuery(values url.Values) ListMenteesQuery {
	return ListMenteesQuery{Q: strings.TrimSpace(values.Get("q"))}
}

func parseOptionalBool(raw, field string) (*bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		return nil, nil
	case "true", "1":
		v := true
		return &v, nil
	case "false", "0":
		v := false
		return &v, nil
	default:
		return nil, fmt.Errorf("%s must be true or false", field)
	}
}

type PatchRegistrationDeskRequest struct {
	Email     string `json:"email"`
	Present   *bool  `json:"present"`
	KitIssued *bool  `json:"kit_issued"`
}

func (r *PatchRegistrationDeskRequest) Validate() error {
	if strings.TrimSpace(r.Email) == "" {
		return fmt.Errorf("email is required")
	}
	if r.Present == nil && r.KitIssued == nil {
		return fmt.Errorf("at least one of present or kit_issued is required")
	}
	return nil
}

type RegistrationStayDTO struct {
	AllotmentID uuid.UUID `json:"allotment_id"`
	RoomID      uuid.UUID `json:"room_id"`
	Status      string    `json:"status"`
	Source      string    `json:"source"`
	CheckInAt   time.Time `json:"check_in_at"`
	CheckOutAt  time.Time `json:"check_out_at"`
}

type RegistrationComplimentaryStayDTO struct {
	CheckInAt  time.Time `json:"check_in_at"`
	CheckOutAt time.Time `json:"check_out_at"`
}

type RegistrationPaperDTO struct {
	PaperID string `json:"paper_id"`
	Title   string `json:"title"`
}

type RegistrationGroupDTO struct {
	ID               string `json:"id"`
	Institution      string `json:"institution"`
	CoordinatorName  string `json:"coordinator_name"`
	CoordinatorEmail string `json:"coordinator_email"`
	IsCoordinator    bool   `json:"is_coordinator"`
}

type DeskMarkerDTO struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type RegistrationDTO struct {
	Email                      string                            `json:"email"`
	Name                       string                            `json:"name"`
	Phone                      *string                           `json:"phone,omitempty"`
	Affiliation                string                            `json:"affiliation"`
	Category                   string                            `json:"category"`
	Status                     string                            `json:"status"`
	Present                    bool                              `json:"present"`
	PresentAt                  *time.Time                        `json:"present_at,omitempty"`
	PresentBy                  *DeskMarkerDTO                    `json:"present_by,omitempty"`
	KitIssued                  bool                              `json:"kit_issued"`
	KitIssuedAt                *time.Time                        `json:"kit_issued_at,omitempty"`
	KitIssuedBy                *DeskMarkerDTO                    `json:"kit_issued_by,omitempty"`
	Mentee                     bool                              `json:"mentee"`
	Papers                     []RegistrationPaperDTO            `json:"papers"`
	RegistrationTransactionIDs []string                          `json:"registration_transaction_ids"`
	Stay                       *RegistrationStayDTO              `json:"stay,omitempty"`
	ComplimentaryStay          *RegistrationComplimentaryStayDTO `json:"complimentary_stay,omitempty"`
	Group                      *RegistrationGroupDTO             `json:"group,omitempty"`
	// includeDetail is the only switch that emits stay, group, and transaction ids.
	includeDetail bool
}

// AsDetail marks a roster row for the admin response. Member rows stay unmarked
// so papers, stay, and transaction ids are left out of the JSON. Present/kit stay on every row.
func (d RegistrationDTO) AsDetail() RegistrationDTO {
	d.includeDetail = true
	return d
}

func papersOrEmpty(papers []RegistrationPaperDTO) []RegistrationPaperDTO {
	if papers == nil {
		return []RegistrationPaperDTO{}
	}
	return papers
}

func (d RegistrationDTO) MarshalJSON() ([]byte, error) {
	phone := d.Phone
	papers := papersOrEmpty(d.Papers)
	if d.includeDetail {
		ids := d.RegistrationTransactionIDs
		if ids == nil {
			ids = []string{}
		}
		return json.Marshal(struct {
			Email                      string                            `json:"email"`
			Name                       string                            `json:"name"`
			Phone                      *string                           `json:"phone,omitempty"`
			Affiliation                string                            `json:"affiliation"`
			Category                   string                            `json:"category"`
			Status                     string                            `json:"status"`
			Present                    bool                              `json:"present"`
			PresentAt                  *time.Time                        `json:"present_at,omitempty"`
			PresentBy                  *DeskMarkerDTO                    `json:"present_by,omitempty"`
			KitIssued                  bool                              `json:"kit_issued"`
			KitIssuedAt                *time.Time                        `json:"kit_issued_at,omitempty"`
			KitIssuedBy                *DeskMarkerDTO                    `json:"kit_issued_by,omitempty"`
			Mentee                     bool                              `json:"mentee"`
			Papers                     []RegistrationPaperDTO            `json:"papers"`
			RegistrationTransactionIDs []string                          `json:"registration_transaction_ids"`
			Stay                       *RegistrationStayDTO              `json:"stay,omitempty"`
			ComplimentaryStay          *RegistrationComplimentaryStayDTO `json:"complimentary_stay,omitempty"`
			Group                      *RegistrationGroupDTO             `json:"group,omitempty"`
		}{
			Email:                      d.Email,
			Name:                       d.Name,
			Phone:                      phone,
			Affiliation:                d.Affiliation,
			Category:                   d.Category,
			Status:                     d.Status,
			Present:                    d.Present,
			PresentAt:                  d.PresentAt,
			PresentBy:                  d.PresentBy,
			KitIssued:                  d.KitIssued,
			KitIssuedAt:                d.KitIssuedAt,
			KitIssuedBy:                d.KitIssuedBy,
			Mentee:                     d.Mentee,
			Papers:                     papers,
			RegistrationTransactionIDs: ids,
			Stay:                       d.Stay,
			ComplimentaryStay:          d.ComplimentaryStay,
			Group:                      d.Group,
		})
	}
	return json.Marshal(struct {
		Email       string         `json:"email"`
		Name        string         `json:"name"`
		Phone       *string        `json:"phone,omitempty"`
		Affiliation string         `json:"affiliation"`
		Category    string         `json:"category"`
		Status      string         `json:"status"`
		Present     bool           `json:"present"`
		PresentAt   *time.Time     `json:"present_at,omitempty"`
		PresentBy   *DeskMarkerDTO `json:"present_by,omitempty"`
		KitIssued   bool           `json:"kit_issued"`
		KitIssuedAt *time.Time     `json:"kit_issued_at,omitempty"`
		KitIssuedBy *DeskMarkerDTO `json:"kit_issued_by,omitempty"`
		Mentee      bool           `json:"mentee"`
	}{
		Email:       d.Email,
		Name:        d.Name,
		Phone:       phone,
		Affiliation: d.Affiliation,
		Category:    d.Category,
		Status:      d.Status,
		Present:     d.Present,
		PresentAt:   d.PresentAt,
		PresentBy:   d.PresentBy,
		KitIssued:   d.KitIssued,
		KitIssuedAt: d.KitIssuedAt,
		KitIssuedBy: d.KitIssuedBy,
		Mentee:      d.Mentee,
	})
}

type MenteeDTO struct {
	Email       string         `json:"email"`
	Name        string         `json:"name"`
	WhatsApp    string         `json:"whatsapp"`
	Country     *string        `json:"country,omitempty"`
	State       *string        `json:"state,omitempty"`
	City        *string        `json:"city,omitempty"`
	FirstTime   bool           `json:"first_time"`
	Affiliation string         `json:"affiliation"`
	Role        string         `json:"role"`
	Goal        string         `json:"goal"`
	Mentee      bool           `json:"mentee"`
	Status      string         `json:"status,omitempty"`
	Present     bool           `json:"present"`
	PresentAt   *time.Time     `json:"present_at,omitempty"`
	PresentBy   *DeskMarkerDTO `json:"present_by,omitempty"`
	KitIssued   bool           `json:"kit_issued"`
	KitIssuedAt *time.Time     `json:"kit_issued_at,omitempty"`
	KitIssuedBy *DeskMarkerDTO `json:"kit_issued_by,omitempty"`
}

type ListMenteesResponse struct {
	Mentees []MenteeDTO `json:"mentees"`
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
