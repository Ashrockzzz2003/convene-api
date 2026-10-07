package usersmodels

import (
	"net/url"
	"testing"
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
