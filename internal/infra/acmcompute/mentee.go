package acmcompute

import (
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
)

type menteeRow struct {
	UserID      string    `db:"user_id"`
	Name        string    `db:"name"`
	UserEmail   string    `db:"user_email"`
	FormEmail   string    `db:"form_email"`
	Whatsapp    string    `db:"whatsapp"`
	Country     *string   `db:"country"`
	State       *string   `db:"state"`
	City        *string   `db:"city"`
	FirstTime   bool      `db:"first_time"`
	Affiliation string    `db:"affiliation"`
	Role        string    `db:"role"`
	Goal        string    `db:"goal"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

// Mentee is one mentorship_request volunteer, keyed by normalized email.
type Mentee struct {
	UserID      string
	Email       string
	Name        string
	WhatsApp    string
	Country     *string
	State       *string
	City        *string
	FirstTime   bool
	Affiliation string
	Role        string
	Goal        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func menteeEmail(row menteeRow) string {
	email := textutils.NormalizeEmail(row.UserEmail)
	if email != "" {
		return email
	}
	return textutils.NormalizeEmail(row.FormEmail)
}

// MapMentees collapses ACM mentorship rows by normalized email. User email
// wins over the form copy. A later duplicate email replaces the earlier row.
func MapMentees(rows []menteeRow) []Mentee {
	byEmail := make(map[string]*Mentee, len(rows))
	order := make([]string, 0, len(rows))
	for i := range rows {
		row := rows[i]
		email := menteeEmail(row)
		if email == "" {
			continue
		}
		item := Mentee{
			UserID:      strings.TrimSpace(row.UserID),
			Email:       email,
			Name:        strings.TrimSpace(row.Name),
			WhatsApp:    strings.TrimSpace(row.Whatsapp),
			Country:     trimPtr(row.Country),
			State:       trimPtr(row.State),
			City:        trimPtr(row.City),
			FirstTime:   row.FirstTime,
			Affiliation: strings.TrimSpace(row.Affiliation),
			Role:        strings.TrimSpace(row.Role),
			Goal:        strings.TrimSpace(row.Goal),
			CreatedAt:   row.CreatedAt.UTC(),
			UpdatedAt:   row.UpdatedAt.UTC(),
		}
		if _, ok := byEmail[email]; !ok {
			order = append(order, email)
		}
		byEmail[email] = &item
	}
	out := make([]Mentee, 0, len(order))
	for _, email := range order {
		out = append(out, *byEmail[email])
	}
	return out
}
