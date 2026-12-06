package acmcompute

import (
	"strconv"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	StatusPending = "pending"
	StatusDone    = "done"
)

// attendeeRow is one Neon join row. A user with two registrations or two
// payment attempts produces multiple rows that GroupAttendees collapses by email.
type attendeeRow struct {
	UserID                string      `db:"user_id"`
	Name                  string      `db:"name"`
	Email                 string      `db:"email"`
	PhoneNumber           *string     `db:"phone_number"`
	UniversityName        *string     `db:"university_name"`
	CompanyName           *string     `db:"company_name"`
	Category              string      `db:"category"`
	Status                string      `db:"status"`
	RegistrationTxnID     *string     `db:"registration_txn_id"`
	RegistrationTxnStatus *string     `db:"registration_txn_status"`
	PaperPublicID         *string     `db:"paper_public_id"`
	PaperTitle            *string     `db:"paper_title"`
	ArrivalDate           pgtype.Date `db:"arrival_date"`
	DepartureDate         pgtype.Date `db:"departure_date"`
	NeedsAccommodation    bool        `db:"needs_accommodation"`
	GroupID               *string     `db:"group_id"`
	GroupInstitution      *string     `db:"group_institution"`
	GroupCoordinatorName  *string     `db:"group_coordinator_name"`
	GroupCoordinatorEmail *string     `db:"group_coordinator_email"`
}

// Paper is one conference paper a registration points at. PaperID is the
// public identifier (for example "24" or "W1"), not the ACM row UUID.
type Paper struct {
	PaperID string
	Title   string
}

type RegistrationGroup struct {
	ID               string
	Institution      string
	CoordinatorName  string
	CoordinatorEmail string
}

type Attendee struct {
	Email              string
	Name               string
	Phone              *string
	Affiliation        string
	Category           string
	Status             string
	RegistrationTxnIDs []string
	Papers             []Paper
	ArrivalDate        *time.Time
	DepartureDate      *time.Time
	NeedsAccommodation bool
	Group              *RegistrationGroup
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
		rowAffiliation := mergeAffiliation(row.UniversityName, row.CompanyName)
		att, ok := byEmail[email]
		if !ok {
			phone := trimPtr(row.PhoneNumber)
			att = &Attendee{
				Email:              email,
				Name:               strings.TrimSpace(row.Name),
				Phone:              phone,
				Affiliation:        rowAffiliation,
				Category:           rowCategory,
				Status:             rowStatus,
				RegistrationTxnIDs: nil,
			}
			copyStayDates(att, row)
			copyGroup(att, row)
			byEmail[email] = att
			categoryStatus[email] = rowStatus
			order = append(order, email)
		} else {
			if att.Affiliation == "" && rowAffiliation != "" {
				att.Affiliation = rowAffiliation
			}
			att.Status = preferStatus(att.Status, rowStatus)
			nextCat := preferCategory(att.Category, categoryStatus[email], rowCategory, rowStatus)
			if nextCat != att.Category {
				att.Category = nextCat
				categoryStatus[email] = rowStatus
				copyStayDates(att, row)
				copyGroup(att, row)
			} else if rowCategory == att.Category && statusRank(rowStatus) >= statusRank(categoryStatus[email]) {
				categoryStatus[email] = rowStatus
				copyStayDates(att, row)
				if group := groupFromRow(row); group != nil {
					att.Group = group
				}
			}
		}
		if txnID := trimPtr(row.RegistrationTxnID); txnID != nil && succeededTxn(row.RegistrationTxnStatus) {
			att.RegistrationTxnIDs = appendUnique(att.RegistrationTxnIDs, *txnID)
		}
		if !cancelledRegistration(row.Status) {
			att.Papers = appendPaper(att.Papers, trimPtr(row.PaperPublicID), trimPtr(row.PaperTitle))
		}
	}
	out := make([]Attendee, 0, len(order))
	for _, email := range order {
		att := *byEmail[email]
		sortPapers(att.Papers)
		out = append(out, att)
	}
	return out
}

func cancelledRegistration(status string) bool {
	return strings.EqualFold(strings.TrimSpace(status), "cancelled")
}

func appendPaper(papers []Paper, id, title *string) []Paper {
	if id == nil {
		return papers
	}
	paperID := strings.TrimSpace(*id)
	if paperID == "" {
		return papers
	}
	for _, existing := range papers {
		if existing.PaperID == paperID {
			return papers
		}
	}
	name := ""
	if title != nil {
		name = strings.TrimSpace(*title)
	}
	return append(papers, Paper{PaperID: paperID, Title: name})
}

func sortPapers(papers []Paper) {
	for i := 1; i < len(papers); i++ {
		item := papers[i]
		j := i
		for j > 0 && paperIDLess(item.PaperID, papers[j-1].PaperID) {
			papers[j] = papers[j-1]
			j--
		}
		papers[j] = item
	}
}

func paperIDLess(a, b string) bool {
	an, aErr := strconv.Atoi(a)
	bn, bErr := strconv.Atoi(b)
	aOK := aErr == nil
	bOK := bErr == nil
	switch {
	case aOK && bOK:
		return an < bn
	case aOK:
		return true
	case bOK:
		return false
	default:
		return a < b
	}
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

func trimString(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}

func mergeAffiliation(uni, comp *string) string {
	u := trimString(uni)
	c := trimString(comp)
	switch {
	case u != "" && c != "":
		if strings.EqualFold(u, c) {
			return u
		}
		return u + " | " + c
	case u != "":
		return u
	case c != "":
		return c
	default:
		return ""
	}
}

func copyStayDates(att *Attendee, row attendeeRow) {
	att.ArrivalDate = fromPgDate(row.ArrivalDate)
	att.DepartureDate = fromPgDate(row.DepartureDate)
	att.NeedsAccommodation = row.NeedsAccommodation
}

func copyGroup(att *Attendee, row attendeeRow) {
	att.Group = groupFromRow(row)
}

func groupFromRow(row attendeeRow) *RegistrationGroup {
	id := trimString(row.GroupID)
	if id == "" {
		return nil
	}
	return &RegistrationGroup{
		ID:               id,
		Institution:      trimString(row.GroupInstitution),
		CoordinatorName:  trimString(row.GroupCoordinatorName),
		CoordinatorEmail: textutils.NormalizeEmail(trimString(row.GroupCoordinatorEmail)),
	}
}

func fromPgDate(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := time.Date(d.Time.Year(), d.Time.Month(), d.Time.Day(), 0, 0, 0, 0, time.UTC)
	return &t
}
