package accommodationmodels

import (
	"net/url"
	"testing"
	"time"
)

func TestParseAvailabilityQuery_AllOptional(t *testing.T) {
	q, err := ParseAvailabilityQuery(url.Values{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.Gender != nil || q.Sharing != nil || q.AC != nil || q.AttachedBathroom != nil {
		t.Fatalf("expected all-nil query, got %+v", q)
	}
}

func TestParseAvailabilityQuery_FullCombo(t *testing.T) {
	values := url.Values{}
	values.Set("gender", "female")
	values.Set("sharing", "true")
	values.Set("ac", "0")
	values.Set("attached_bathroom", "TRUE")

	q, err := ParseAvailabilityQuery(values)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.Gender == nil || *q.Gender != GenderFemale {
		t.Fatalf("gender: want FEMALE, got %v", q.Gender)
	}
	if q.Sharing == nil || !*q.Sharing {
		t.Fatalf("sharing: want true, got %v", q.Sharing)
	}
	if q.AC == nil || *q.AC {
		t.Fatalf("ac: want false, got %v", q.AC)
	}
	if q.AttachedBathroom == nil || !*q.AttachedBathroom {
		t.Fatalf("attached_bathroom: want true, got %v", q.AttachedBathroom)
	}
}

func TestParseAvailabilityQuery_Invalid(t *testing.T) {
	cases := map[string]url.Values{
		"bad gender": {"gender": {"OTHER"}},
		"bad bool":   {"ac": {"maybe"}},
		"bad share":  {"sharing": {"2"}},
	}
	for name, values := range cases {
		if _, err := ParseAvailabilityQuery(values); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestParsePartnerGuestEmail(t *testing.T) {
	got, err := ParsePartnerGuestEmail(url.Values{"email": {"  Jane.Doe@Gmail.com "}})
	if err != nil {
		t.Fatalf("valid email rejected: %v", err)
	}
	if got != "Jane.Doe@Gmail.com" {
		t.Fatalf("want trimmed address, got %q", got)
	}
	if _, err := ParsePartnerGuestEmail(url.Values{}); err == nil {
		t.Error("missing email should fail")
	}
	if _, err := ParsePartnerGuestEmail(url.Values{"email": {"not-an-email"}}); err == nil {
		t.Error("invalid email should fail")
	}
}

func boolPtr(b bool) *bool { return &b }

func validAllocate() PartnerAllocateRequest {
	return PartnerAllocateRequest{
		GuestName:  "Jane Doe",
		GuestEmail: "jane@example.com",
		Gender:     "female",
		Preferences: PartnerPreferences{
			Sharing:          boolPtr(true),
			AC:               boolPtr(false),
			AttachedBathroom: boolPtr(true),
		},
		RegistrationTransactionIDs: []string{"txn_1"},
		CheckInAt:                  time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC),
		CheckOutAt:                 time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC),
	}
}

func TestPartnerAllocateRequest_Validate(t *testing.T) {
	req := validAllocate()
	if err := req.Validate(); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
	cat := req.Category()
	if cat.Gender != GenderFemale || !cat.Sharing || cat.AC || !cat.AttachedBathroom {
		t.Fatalf("unexpected category %+v", cat)
	}

	bad := validAllocate()
	bad.Preferences.AC = nil
	if err := bad.Validate(); err == nil {
		t.Error("missing preferences.ac should fail")
	}

	bad = validAllocate()
	bad.RegistrationTransactionIDs = nil
	if err := bad.Validate(); err == nil {
		t.Error("empty registration_transaction_ids should fail")
	}

	bad = validAllocate()
	bad.RegistrationTransactionIDs = []string{" "}
	if err := bad.Validate(); err == nil {
		t.Error("blank registration transaction id should fail")
	}

	bad = validAllocate()
	bad.Gender = "X"
	if err := bad.Validate(); err == nil {
		t.Error("invalid gender should fail")
	}

	bad = validAllocate()
	bad.CheckOutAt = bad.CheckInAt
	if err := bad.Validate(); err == nil {
		t.Error("check_out_at must be after check_in_at")
	}
}

func TestPartnerVerifyRequest_Validate(t *testing.T) {
	if err := (&PartnerVerifyRequest{TransactionID: "pay_1"}).Validate(); err != nil {
		t.Fatalf("valid verify rejected: %v", err)
	}
	if err := (&PartnerVerifyRequest{TransactionID: "  "}).Validate(); err == nil {
		t.Error("blank transaction_id should fail")
	}
	neg := -1.0
	if err := (&PartnerVerifyRequest{TransactionID: "pay_1", Amount: &neg}).Validate(); err == nil {
		t.Error("negative amount should fail")
	}
}
