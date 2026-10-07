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

func GroupAttendees(rows []attendeeRow) []Attendee {
	byEmail := make(map[string]*Attendee, len(rows))
	order := make([]string, 0, len(rows))
	for i := range rows {
		row := rows[i]
		email := textutils.NormalizeEmail(row.Email)
		if email == "" {
			continue
		}
		att, ok := byEmail[email]
		if !ok {
			phone := trimPtr(row.PhoneNumber)
			att = &Attendee{
				Email:              email,
				Name:               strings.TrimSpace(row.Name),
				Phone:              phone,
				Category:           strings.TrimSpace(row.Category),
				Status:             MapStatus(row.Status),
				RegistrationTxnIDs: nil,
			}
			byEmail[email] = att
			order = append(order, email)
		} else {
			att.Status = preferStatus(att.Status, MapStatus(row.Status))
			if att.Category == "" {
				att.Category = strings.TrimSpace(row.Category)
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
