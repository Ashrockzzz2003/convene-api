package partnerauth

import (
	"testing"
	"time"
)

func TestVerifyAcceptsAnyConfiguredKey(t *testing.T) {
	v := NewVerifier(Config{AccommodationAPIKeys: []string{"key-one", " key-two "}})
	for _, key := range []string{"key-one", "key-two", " key-two\n"} {
		fp, ok := v.Verify(key)
		if !ok {
			t.Fatalf("expected %q to verify", key)
		}
		if len(fp) != 8 {
			t.Fatalf("fingerprint %q should be 8 hex chars", fp)
		}
	}
}

func TestVerifyRejectsUnknownAndEmpty(t *testing.T) {
	v := NewVerifier(Config{AccommodationAPIKeys: []string{"key-one"}})
	for _, key := range []string{"", "   ", "key-on", "key-one1", "KEY-ONE"} {
		if _, ok := v.Verify(key); ok {
			t.Fatalf("expected %q to be rejected", key)
		}
	}
}

func TestVerifierFailsClosedWithoutKeys(t *testing.T) {
	cases := []*Verifier{nil, NewVerifier(Config{}), NewVerifier(Config{AccommodationAPIKeys: []string{"", " "}})}
	for i, v := range cases {
		if v.Configured() {
			t.Fatalf("case %d: expected unconfigured", i)
		}
		if _, ok := v.Verify("anything"); ok {
			t.Fatalf("case %d: expected rejection when no keys configured", i)
		}
	}
}

func TestHoldTTLDefaults(t *testing.T) {
	if got := NewVerifier(Config{}).HoldTTL(); got != 24*time.Hour {
		t.Fatalf("default TTL = %s, want 24h", got)
	}
	if got := NewVerifier(Config{AccommodationHoldTTLMinutes: 30}).HoldTTL(); got != 30*time.Minute {
		t.Fatalf("TTL = %s, want 30m", got)
	}
	var nilV *Verifier
	if got := nilV.HoldTTL(); got != 24*time.Hour {
		t.Fatalf("nil verifier TTL = %s, want 24h", got)
	}
}
