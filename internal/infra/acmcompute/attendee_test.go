package acmcompute

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestMapStatus(t *testing.T) {
	if got := MapStatus("paid"); got != StatusDone {
		t.Fatalf("paid: %s", got)
	}
	if got := MapStatus("PENDING"); got != StatusPending {
		t.Fatalf("pending: %s", got)
	}
	if got := MapStatus(""); got != StatusPending {
		t.Fatalf("empty: %s", got)
	}
}

func TestGroupAttendees_CollapsesSucceededTxnIDsByEmail(t *testing.T) {
	phone := "999"
	succeeded := "succeeded"
	failed := "failed"
	txn1 := "COMPUTE2-REG-1"
	txn2 := "COMPUTE2-REG-2"
	txn3 := "COMPUTE2-REG-3"
	txnFail := "COMPUTE2-REG-FAIL"
	rows := []attendeeRow{
		{
			Name:                  "Ada",
			Email:                 "Ada@Example.com",
			PhoneNumber:           &phone,
			Category:              "Working Group",
			Status:                "paid",
			RegistrationTxnID:     &txn1,
			RegistrationTxnStatus: &succeeded,
		},
		{
			Name:                  "Ada",
			Email:                 "ada@example.com",
			Category:              "Paper Authors (ACM)",
			Status:                "paid",
			RegistrationTxnID:     &txn2,
			RegistrationTxnStatus: &succeeded,
		},
		{
			Name:                  "Ada",
			Email:                 "ada@example.com",
			Category:              "Working Group",
			Status:                "paid",
			RegistrationTxnID:     &txnFail,
			RegistrationTxnStatus: &failed,
		},
		{
			Name:                  "Bob",
			Email:                 "bob@example.com",
			Category:              "Working Group",
			Status:                "pending",
			RegistrationTxnID:     &txn3,
			RegistrationTxnStatus: &failed,
		},
	}

	got := GroupAttendees(rows)
	if len(got) != 2 {
		t.Fatalf("attendees: got %d want 2", len(got))
	}
	ada := got[0]
	if ada.Email != "ada@example.com" {
		t.Fatalf("email: %s", ada.Email)
	}
	if ada.Status != StatusDone {
		t.Fatalf("ada status: %s", ada.Status)
	}
	if len(ada.RegistrationTxnIDs) != 2 {
		t.Fatalf("txn ids: %v", ada.RegistrationTxnIDs)
	}
	bob := got[1]
	if bob.Email != "bob@example.com" || bob.Status != StatusPending {
		t.Fatalf("bob: %+v", bob)
	}
	if len(bob.RegistrationTxnIDs) != 0 {
		t.Fatalf("bob should have no succeeded txn ids: %v", bob.RegistrationTxnIDs)
	}
}

func TestGroupAttendees_PaidWinsOverPending(t *testing.T) {
	succeeded := "succeeded"
	txn := "REG-1"
	got := GroupAttendees([]attendeeRow{
		{Name: "Ada", Email: "ada@example.com", Status: "pending"},
		{
			Name:                  "Ada",
			Email:                 "ada@example.com",
			Status:                "paid",
			RegistrationTxnID:     &txn,
			RegistrationTxnStatus: &succeeded,
		},
	})
	if len(got) != 1 || got[0].Status != StatusDone {
		t.Fatalf("got %+v", got)
	}
}

func TestGroupAttendees_PaidCategoryWinsOverCancelled(t *testing.T) {
	// Ananya-style: cancelled student fee still has a succeeded txn, then a
	// newer paid paper-author registration. Category must follow paid.
	succeeded := "succeeded"
	txn := "COMPUTE26-REG-OLD"
	got := GroupAttendees([]attendeeRow{
		{
			Name:                  "ANANYA S",
			Email:                 "ananyasuresh220@gmail.com",
			Category:              "Attendee – Students (Non-ACM)",
			Status:                "cancelled",
			RegistrationTxnID:     &txn,
			RegistrationTxnStatus: &succeeded,
		},
		{
			Name:     "ANANYA S",
			Email:    "ananyasuresh220@gmail.com",
			Category: "Paper Authors (Non-ACM)",
			Status:   "paid",
		},
	})
	if len(got) != 1 {
		t.Fatalf("attendees: %d", len(got))
	}
	if got[0].Status != StatusDone {
		t.Fatalf("status: %s", got[0].Status)
	}
	if got[0].Category != "Paper Authors (Non-ACM)" {
		t.Fatalf("category: %q", got[0].Category)
	}
	if len(got[0].RegistrationTxnIDs) != 1 || got[0].RegistrationTxnIDs[0] != txn {
		t.Fatalf("txn ids: %v", got[0].RegistrationTxnIDs)
	}
}

func TestGroupAttendees_PaidCategoryNotOverwrittenByCancelled(t *testing.T) {
	got := GroupAttendees([]attendeeRow{
		{
			Name:     "Ada",
			Email:    "ada@example.com",
			Category: "Working Group",
			Status:   "paid",
		},
		{
			Name:     "Ada",
			Email:    "ada@example.com",
			Category: "Attendee – Students (Non-ACM)",
			Status:   "cancelled",
		},
	})
	if len(got) != 1 || got[0].Category != "Working Group" {
		t.Fatalf("got %+v", got)
	}
}

func TestGroupAttendees_LaterPaidCategoryWins(t *testing.T) {
	got := GroupAttendees([]attendeeRow{
		{Name: "Ada", Email: "ada@example.com", Category: "Working Group", Status: "paid"},
		{Name: "Ada", Email: "ada@example.com", Category: "Paper Authors (ACM)", Status: "paid"},
	})
	if len(got) != 1 || got[0].Category != "Paper Authors (ACM)" {
		t.Fatalf("got %+v", got)
	}
}

func TestGroupAttendees_SkipsBlankEmail(t *testing.T) {
	got := GroupAttendees([]attendeeRow{{
		Name:     "Nobody",
		Email:    "  ",
		Category: "Working Group",
		Status:   "paid",
	}})
	if len(got) != 0 {
		t.Fatalf("expected empty, got %+v", got)
	}
}

func TestGroupAttendees_KeepsMultiplePapersAndDropsCancelled(t *testing.T) {
	id10 := "10"
	title10 := "First paper"
	idW1 := "W1"
	titleW1 := "Workshop"
	id35 := "35"
	title35 := "Dropped"
	got := GroupAttendees([]attendeeRow{
		{Name: "Ada", Email: "ada@example.com", Category: "Paper Authors (ACM)", Status: "paid", PaperPublicID: &idW1, PaperTitle: &titleW1},
		{Name: "Ada", Email: "ada@example.com", Category: "Paper Authors (ACM)", Status: "paid", PaperPublicID: &id10, PaperTitle: &title10},
		{Name: "Ada", Email: "ada@example.com", Category: "Paper Authors (ACM)", Status: "paid", PaperPublicID: &id10, PaperTitle: &title10},
		{Name: "Ada", Email: "ada@example.com", Category: "Attendee – Students (Non-ACM)", Status: "cancelled", PaperPublicID: &id35, PaperTitle: &title35},
	})
	if len(got) != 1 {
		t.Fatalf("attendees: %d", len(got))
	}
	papers := got[0].Papers
	if len(papers) != 2 {
		t.Fatalf("papers: %+v", papers)
	}
	if papers[0].PaperID != "10" || papers[0].Title != "First paper" {
		t.Fatalf("first: %+v", papers[0])
	}
	if papers[1].PaperID != "W1" || papers[1].Title != "Workshop" {
		t.Fatalf("second: %+v", papers[1])
	}
}

func TestGroupAttendees_KeepsWinningCategoryStayDates(t *testing.T) {
	got := GroupAttendees([]attendeeRow{
		{
			Name:     "Ada",
			Email:    "ada@example.com",
			Category: "Attendee – Students (Non-ACM)",
			Status:   "cancelled",
		},
		{
			Name:               "Ada",
			Email:              "ada@example.com",
			Category:           "Organizer",
			Status:             "paid",
			ArrivalDate:        pgDate(2026, 12, 16),
			DepartureDate:      pgDate(2026, 12, 20),
			NeedsAccommodation: false,
		},
	})
	if len(got) != 1 || got[0].Category != "Organizer" {
		t.Fatalf("got %+v", got)
	}
	if got[0].ArrivalDate == nil || !got[0].ArrivalDate.Equal(time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("arrival: %v", got[0].ArrivalDate)
	}
	if got[0].DepartureDate == nil || !got[0].DepartureDate.Equal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("departure: %v", got[0].DepartureDate)
	}
}

func TestGroupAttendees_MergesAffiliation(t *testing.T) {
	strPtr := func(s string) *string { return &s }

	got := GroupAttendees([]attendeeRow{
		{
			Name:           "Uni Only",
			Email:          "uni@example.com",
			UniversityName: strPtr("  Amrita Vishwa Vidyapeetham  "),
			Status:         "paid",
		},
		{
			Name:        "Comp Only",
			Email:       "comp@example.com",
			CompanyName: strPtr("  Raspberry Pi Foundation "),
			Status:      "paid",
		},
		{
			Name:           "Both Distinct",
			Email:          "both@example.com",
			UniversityName: strPtr("UNSW"),
			CompanyName:    strPtr("Acme Labs"),
			Status:         "paid",
		},
		{
			Name:           "Both Identical",
			Email:          "same@example.com",
			UniversityName: strPtr("SRM University"),
			CompanyName:    strPtr("srm university"),
			Status:         "paid",
		},
		{
			Name:           "Neither",
			Email:          "none@example.com",
			UniversityName: strPtr("   "),
			CompanyName:    nil,
			Status:         "pending",
		},
		{
			Name:   "Later Filled",
			Email:  "later@example.com",
			Status: "pending",
		},
		{
			Name:        "Later Filled",
			Email:       "later@example.com",
			CompanyName: strPtr("Interview Kickstart"),
			Status:      "paid",
		},
	})

	want := map[string]string{
		"uni@example.com":   "Amrita Vishwa Vidyapeetham",
		"comp@example.com":  "Raspberry Pi Foundation",
		"both@example.com":  "UNSW | Acme Labs",
		"same@example.com":  "SRM University",
		"none@example.com":  "",
		"later@example.com": "Interview Kickstart",
	}
	if len(got) != len(want) {
		t.Fatalf("attendees: got %d want %d", len(got), len(want))
	}
	for _, att := range got {
		if att.Affiliation != want[att.Email] {
			t.Fatalf("%s: got affiliation %q want %q", att.Email, att.Affiliation, want[att.Email])
		}
	}
}

func TestGroupAttendees_KeepsGroupMetadataFromWinningRow(t *testing.T) {
	strPtr := func(s string) *string { return &s }

	got := GroupAttendees([]attendeeRow{
		{
			Name:                  "Dr. Member",
			Email:                 "member@srmist.edu.in",
			Category:              "Attendee – Group",
			Status:                "paid",
			GroupID:               strPtr("grp-1"),
			GroupInstitution:      strPtr("  SRM Institute  "),
			GroupCoordinatorName:  strPtr("  Dr. Lead  "),
			GroupCoordinatorEmail: strPtr("  Lead@SRMIST.EDU.IN "),
		},
		{
			Name:     "Dr. Member",
			Email:    "member@srmist.edu.in",
			Category: "Attendee – Students (Non-ACM)",
			Status:   "cancelled",
		},
	})
	if len(got) != 1 {
		t.Fatalf("attendees: got %d want 1", len(got))
	}
	if got[0].Group == nil {
		t.Fatal("expected group metadata")
	}
	if got[0].Group.ID != "grp-1" || got[0].Group.Institution != "SRM Institute" || got[0].Group.CoordinatorName != "Dr. Lead" || got[0].Group.CoordinatorEmail != "lead@srmist.edu.in" {
		t.Fatalf("unexpected group: %+v", got[0].Group)
	}
}

func pgDate(year, month, day int) pgtype.Date {
	return pgtype.Date{
		Time:             time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC),
		Valid:            true,
		InfinityModifier: pgtype.Finite,
	}
}
