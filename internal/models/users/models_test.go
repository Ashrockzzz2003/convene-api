package usersmodels

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestParseListRegistrationsQuery(t *testing.T) {
	t.Parallel()

	q, err := ParseListRegistrationsQuery(url.Values{"present": []string{"true"}, "kit_issued": []string{"false"}})
	if err != nil {
		t.Fatal(err)
	}
	if q.Present == nil || !*q.Present {
		t.Fatalf("present = %v", q.Present)
	}
	if q.KitIssued == nil || *q.KitIssued {
		t.Fatalf("kit_issued = %v", q.KitIssued)
	}

	if _, err := ParseListRegistrationsQuery(url.Values{"present": []string{"maybe"}}); err == nil {
		t.Fatal("expected present error")
	}
}

func TestPatchRegistrationDeskRequestValidate(t *testing.T) {
	t.Parallel()

	present := true
	req := &PatchRegistrationDeskRequest{Email: "ada@example.com", Present: &present}
	if err := req.Validate(); err != nil {
		t.Fatal(err)
	}
	req = &PatchRegistrationDeskRequest{Email: "ada@example.com"}
	if err := req.Validate(); err == nil {
		t.Fatal("expected at-least-one error")
	}
	req = &PatchRegistrationDeskRequest{Present: &present}
	if err := req.Validate(); err == nil {
		t.Fatal("expected email error")
	}
}

func TestRegistrationDTOMemberIncludesDesk(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC()
	body, err := json.Marshal(RegistrationDTO{
		Email:       "ada@example.com",
		Name:        "Ada",
		Status:      StatusDone,
		Present:     true,
		PresentAt:   &now,
		PresentBy:   &DeskMarkerDTO{Email: "desk@example.com", Name: "Desk Staff"},
		KitIssued:   true,
		KitIssuedAt: &now,
	})
	if err != nil {
		t.Fatal(err)
	}
	raw := string(body)
	if !strings.Contains(raw, `"present":true`) || !strings.Contains(raw, `"kit_issued":true`) {
		t.Fatalf("member JSON should include desk flags: %s", raw)
	}
	if !strings.Contains(raw, `"present_by"`) || !strings.Contains(raw, `"desk@example.com"`) {
		t.Fatalf("member JSON should include present_by: %s", raw)
	}
	if strings.Contains(raw, `"papers"`) {
		t.Fatalf("member JSON should omit papers: %s", raw)
	}
}

func TestRegistrationDTODetailIncludesDesk(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC()
	body, err := json.Marshal(RegistrationDTO{
		Email:     "ada@example.com",
		Name:      "Ada",
		Status:    StatusDone,
		Present:   true,
		PresentAt: &now,
	}.AsDetail())
	if err != nil {
		t.Fatal(err)
	}
	raw := string(body)
	if !strings.Contains(raw, `"present":true`) {
		t.Fatalf("admin JSON should include present: %s", raw)
	}
}
