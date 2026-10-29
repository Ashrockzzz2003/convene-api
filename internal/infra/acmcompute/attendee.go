package acmcompute

import (
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
)

const (
	StatusPending = "pending"
	StatusDone    = "done"
)

// attendeeRow is one Neon join row. A user with two registrations or two
// payment attempts produces multiple rows that GroupAttendees collapses by email.
type attendeeRow struct {
	UserID                string  `db:"user_id"`
	Name                  string  `db:"name"`
	Email                 string  `db:"email"`
	PhoneNumber           *string `db:"phone_number"`
	Category              string  `db:"category"`
	Status                string  `db:"status"`
	RegistrationTxnID     *string `db:"registration_txn_id"`
	RegistrationTxnStatus *string `db:"registration_txn_status"`
}

type Attendee struct {
	Email              string
	Name               string
	Phone              *string
	Category           string
	Status             string
	RegistrationTxnIDs []string
}

func MapStatus(acm string) string {
	switch strings.ToLower(strings.TrimSpace(acm)) {
	case "paid":
		return StatusDone
	case "pending":
		return StatusPending
	default:
		s := strings.ToLower(strings.TrimSpace(acm))
		if s == "" {
			return StatusPending
		}
		return s
	}
}

func preferStatus(cur, next string) string {
	if cur == StatusDone || next == StatusDone {
		return StatusDone
	}
	if cur == "" {
		return next
	}
	return cur
}

// statusRank prefers paid over pending over cancelled/other when picking a
// registration category for a collapsed attendee.
func statusRank(mapped string) int {
	switch mapped {
	case StatusDone:
		return 2
	case StatusPending:
		return 1
	default:
		return 0
	}
}

// preferCategory keeps the category from the stronger registration status.
// Equal status keeps the later row (call order). Empty next never wins.
func preferCategory(curCat, curMappedStatus, nextCat, nextMappedStatus string) string {
	nextCat = strings.TrimSpace(nextCat)
	if nextCat == "" {
		return curCat
	}
	if strings.TrimSpace(curCat) == "" {
		return nextCat
	}
	if statusRank(nextMappedStatus) > statusRank(curMappedStatus) {
		return nextCat
	}
	if statusRank(nextMappedStatus) == statusRank(curMappedStatus) {
		return nextCat
	}
	return curCat
}

func GroupAttendees(rows []attendeeRow) []Attendee {
	byEmail := make(map[string]*Attendee, len(rows))
	// categoryStatus tracks which mapped registration status owned the
	// current category, so a later cancelled row cannot overwrite a paid one.
	categoryStatus := make(map[string]string, len(rows))
	order := make([]string, 0, len(rows))
	for i := range rows {
		row := rows[i]
		email := textutils.NormalizeEmail(row.Email)
		if email == "" {
			continue
		}
		rowStatus := MapStatus(row.Status)
		rowCategory := strings.TrimSpace(row.Category)
		att, ok := byEmail[email]
		if !ok {
			phone := trimPtr(row.PhoneNumber)
			att = &Attendee{
				Email:              email,
				Name:               strings.TrimSpace(row.Name),
				Phone:              phone,
				Category:           rowCategory,
				Status:             rowStatus,
				RegistrationTxnIDs: nil,
			}
			byEmail[email] = att
			categoryStatus[email] = rowStatus
			order = append(order, email)
		} else {
			att.Status = preferStatus(att.Status, rowStatus)
			nextCat := preferCategory(att.Category, categoryStatus[email], rowCategory, rowStatus)
			if nextCat != att.Category {
				att.Category = nextCat
				categoryStatus[email] = rowStatus
			}
		}
		if txnID := trimPtr(row.RegistrationTxnID); txnID != nil && succeededTxn(row.RegistrationTxnStatus) {
			att.RegistrationTxnIDs = appendUnique(att.RegistrationTxnIDs, *txnID)
		}
	}
	out := make([]Attendee, 0, len(order))
	for _, email := range order {
		out = append(out, *byEmail[email])
	}
	return out
}

func succeededTxn(status *string) bool {
	if status == nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(*status), "succeeded")
}

func appendUnique(ids []string, id string) []string {
	if id == "" {
		return ids
	}
	for _, existing := range ids {
		if existing == id {
			return ids
		}
	}
	return append(ids, id)
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}
