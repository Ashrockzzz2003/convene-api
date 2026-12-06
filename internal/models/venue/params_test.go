package venuemodels

import (
	"net/url"
	"testing"
)

func TestParseVenueID(t *testing.T) {
	id, err := ParseVenueID("01a0be9d-31a1-77e7-87d9-a0c7993a9e81")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if id.String() != "01a0be9d-31a1-77e7-87d9-a0c7993a9e81" {
		t.Fatalf("got %s", id)
	}
	if _, err := ParseVenueID("not-a-uuid"); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseListVenuesQuery(t *testing.T) {
	q, err := ParseListVenuesQuery(url.Values{
		"org_id":         {"0198c2d1-0000-7000-8000-000000000007"},
		"include_hidden": {"true"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if q.OrgID == nil || !q.IncludeHidden {
		t.Fatalf("%+v", q)
	}
	if _, err := ParseListVenuesQuery(url.Values{"org_id": {"bad"}}); err == nil {
		t.Fatal("expected invalid org_id")
	}
}
