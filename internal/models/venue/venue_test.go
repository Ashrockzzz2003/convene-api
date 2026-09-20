package venuemodels

import (
	"encoding/json"
	"testing"
)

func TestValidateFoodMeta(t *testing.T) {
	ok := json.RawMessage(`{"menu":[{"date":"2026-09-20","meals":[{"meal":"LUNCH","items":[{"name":"Thali"}]}]}]}`)
	if err := ValidateFoodMeta(ok); err != nil {
		t.Fatalf("expected ok: %v", err)
	}
	bad := json.RawMessage(`{"menu":[{"date":"2026-09-20","meals":[{"meal":"BRUNCH","items":[{"name":"x"}]}]}]}`)
	if err := ValidateFoodMeta(bad); err == nil {
		t.Fatal("expected invalid meal error")
	}
	if err := ValidateFoodMeta(nil); err != nil {
		t.Fatalf("nil meta ok: %v", err)
	}
}
