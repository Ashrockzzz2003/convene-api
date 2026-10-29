package acmcompute

import "testing"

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
