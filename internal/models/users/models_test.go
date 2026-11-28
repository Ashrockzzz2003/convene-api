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
		Affiliation:                "Amrita | Acme",
		Category:                   "Students",
		Status:                     StatusDone,
		Papers:                     []RegistrationPaperDTO{{PaperID: "24", Title: "A paper"}},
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
	if !strings.Contains(body, `"affiliation":"Amrita | Acme"`) {
		t.Fatalf("member json missing affiliation: %s", body)
	}
	if strings.Contains(body, "stay") || strings.Contains(body, "registration_transaction_ids") || strings.Contains(body, "txn-1") || strings.Contains(body, "allotment_id") || strings.Contains(body, "papers") || strings.Contains(body, "paper_id") || strings.Contains(body, "complimentary") {
		t.Fatalf("member json leaked detail: %s", body)
	}
	admin, err := json.Marshal(dto.AsDetail())
	if err != nil {
		t.Fatal(err)
	}
	adminBody := string(admin)
	if !strings.Contains(adminBody, `"affiliation":"Amrita | Acme"`) || !strings.Contains(adminBody, "registration_transaction_ids") || !strings.Contains(adminBody, "stay") || !strings.Contains(adminBody, `"paper_id":"24"`) {
		t.Fatalf("detail json: %s", adminBody)
	}
	empty, err := json.Marshal(RegistrationDTO{Email: "x@y.z", Name: "Empty", Category: "Guest", Status: StatusPending})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(empty), `"affiliation":""`) {
		t.Fatalf("empty affiliation should serialize as empty string: %s", string(empty))
	}
}
