package accommodationmodels

import (
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"
)

func conferenceStay() (time.Time, time.Time) {
	return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
}

func availabilityValues(extra url.Values) url.Values {
	in, out := conferenceStay()
	values := url.Values{}
	values.Set("check_in", in.Format(time.RFC3339))
	values.Set("check_out", out.Format(time.RFC3339))
	for k, vs := range extra {
		values[k] = vs
	}
	return values
}

func TestParseAvailabilityQuery_DatesRequired(t *testing.T) {
	if _, err := ParseAvailabilityQuery(url.Values{}); err == nil {
		t.Fatal("missing dates should fail")
	}
	onlyIn := url.Values{"check_in": {"2026-12-01T00:00:00Z"}}
	if _, err := ParseAvailabilityQuery(onlyIn); err == nil {
		t.Fatal("missing check_out should fail")
	}
}

func TestParseAvailabilityQuery_CategoryOptional(t *testing.T) {
	q, err := ParseAvailabilityQuery(availabilityValues(nil))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.Gender != nil || q.Sharing != nil || q.AC != nil || q.AttachedBathroom != nil {
		t.Fatalf("expected all-nil category filters, got %+v", q)
	}
	if !q.CheckIn.Equal(ConferenceStayStart) {
		t.Fatalf("check_in: got %v", q.CheckIn)
	}
}

func TestParseAvailabilityQuery_FullCombo(t *testing.T) {
	values := availabilityValues(url.Values{
		"gender":            {"female"},
		"sharing":           {"true"},
		"ac":                {"0"},
		"attached_bathroom": {"TRUE"},
	})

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
		"bad gender": availabilityValues(url.Values{"gender": {"OTHER"}}),
		"bad bool":   availabilityValues(url.Values{"ac": {"maybe"}}),
		"bad share":  availabilityValues(url.Values{"sharing": {"2"}}),
		"bad date":   {"check_in": {"2026-12-01"}, "check_out": {"2026-12-03T00:00:00Z"}},
		"outside": availabilityValues(url.Values{
			"check_in":  {"2026-12-10T00:00:00Z"},
			"check_out": {"2026-12-13T00:00:00Z"},
		}),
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
	in, out := conferenceStay()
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
		CheckInAt:                  in,
		CheckOutAt:                 out,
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

	bad = validAllocate()
	bad.CheckInAt = time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	bad.CheckOutAt = time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
	if err := bad.Validate(); err == nil {
		t.Error("stay outside conference window should fail")
	}
}

func TestStaysOverlap(t *testing.T) {
	d := func(day int) time.Time {
		return time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)
	}
	if !StaysOverlap(d(1), d(3), d(2), d(4)) {
		t.Error("2-4 should overlap 1-3")
	}
	if StaysOverlap(d(1), d(3), d(3), d(7)) {
		t.Error("checkout on the 3rd must not overlap check-in on the 3rd")
	}
	if StaysOverlap(d(1), d(3), d(4), d(7)) {
		t.Error("1-3 and 4-7 should not overlap")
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

func TestUpdateBedAllotmentRequest_Validate(t *testing.T) {
	if err := (&UpdateBedAllotmentRequest{}).Validate(); err == nil {
		t.Error("empty update should fail")
	}
	nilID := uuid.Nil
	if err := (&UpdateBedAllotmentRequest{RoomID: &nilID}).Validate(); err == nil {
		t.Error("zero room_id should fail")
	}
	validID := uuid.New()
	if err := (&UpdateBedAllotmentRequest{RoomID: &validID}).Validate(); err != nil {
		t.Fatalf("valid room_id alone should succeed: %v", err)
	}
	ext := "extended"
	if err := (&UpdateBedAllotmentRequest{AmendmentType: &ext}).Validate(); err != nil {
		t.Fatalf("valid amendment_type alone should succeed: %v", err)
	}
	bad := "INVALID_TYPE"
	if err := (&UpdateBedAllotmentRequest{RoomID: &validID, AmendmentType: &bad}).Validate(); err == nil {
		t.Error("invalid amendment_type should fail")
	}
}

func TestPartnerUpdateAllocationRequest_Validate(t *testing.T) {
	if err := (&PartnerUpdateAllocationRequest{}).Validate(); err == nil {
		t.Error("empty partner update should fail")
	}
	_, out := conferenceStay()
	if err := (&PartnerUpdateAllocationRequest{CheckOutAt: &out}).Validate(); err != nil {
		t.Fatalf("check_out_at alone should pass: %v", err)
	}
	tr, fa := true, false
	if err := (&PartnerUpdateAllocationRequest{
		Preferences: &PartnerPreferences{Sharing: &fa, AC: &tr},
	}).Validate(); err == nil {
		t.Error("incomplete preferences should fail")
	}
	if err := (&PartnerUpdateAllocationRequest{
		Preferences: &PartnerPreferences{Sharing: &fa, AC: &tr, AttachedBathroom: &tr},
	}).Validate(); err != nil {
		t.Fatalf("full preferences should pass: %v", err)
	}
	neg := -5.0
	if err := (&PartnerUpdateAllocationRequest{CheckOutAt: &out, Amount: &neg}).Validate(); err == nil {
		t.Error("negative amount should fail")
	}
}
