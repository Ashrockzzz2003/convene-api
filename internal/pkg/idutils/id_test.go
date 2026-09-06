package uuidutils

import "testing"

func TestNewV7(t *testing.T) {
	id := NewUUID()

	if id.Version() != 7 {
		t.Errorf("NewV7() version = %d, want 7", id.Version())
	}

	if id.Variant() != 1 {
		t.Errorf("NewV7() variant = %d, want RFC 9562", id.Variant())
	}
}
