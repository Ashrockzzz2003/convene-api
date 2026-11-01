package usersmodels

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestParseListRegistrationsQuery(t *testing.T) {
	q, err := ParseListRegistrationsQuery(url.Values{})
	if err != nil {
		t.Fatal(err)
	}
	if q.Q != "" || q.Status != "" {
		t.Fatalf("empty: %+v", q)
	}
	q, err = ParseListRegistrationsQuery(url.Values{"q": {"  Ada  "}, "status": {"DONE"}})
	if err != nil {
		t.Fatal(err)
	}
	if q.Q != "Ada" || q.Status != StatusDone {
		t.Fatalf("trimmed: %+v", q)
	}
	if _, err := ParseListRegistrationsQuery(url.Values{"status": {"paid"}}); err == nil {
		t.Fatal("invalid status should fail")
	}
}

func TestRegistrationJSONOmitsDetailUnlessMarked(t *testing.T) {
	phone := "999"
	dto := RegistrationDTO{
		Email:                      "a@b.c",
		Name:                       "Ada",
		Phone:                      &phone,
		Category:                   "Students",
		Status:                     StatusDone,
		RegistrationTransactionIDs: []string{"txn-1"},
		Stay: &RegistrationStayDTO{
			AllotmentID: uuid.MustParse("0198c2d1-0000-7000-8000-000000000003"),
			RoomID:      uuid.MustParse("0198c2d1-0000-7000-8000-000000000004"),
			Status:      "ACTIVE",
			Source:      "DESK",
		},
	}
	member, err := json.Marshal(dto)
	if err != nil {
		t.Fatal(err)
	}
	body := string(member)
	for _, forbidden := range []string{"stay", "registration_transaction_ids", "txn-1", "allotment_id"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("member json contains %q: %s", forbidden, body)
		}
	}
	admin, err := json.Marshal(dto.AsDetail())
	if err != nil {
		t.Fatal(err)
	}
	adminBody := string(admin)
	if !strings.Contains(adminBody, "registration_transaction_ids") || !strings.Contains(adminBody, "stay") {
		t.Fatalf("detail json: %s", adminBody)
	}
}
