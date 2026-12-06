package transportmodels

import "testing"

func TestMergeTransportNotes(t *testing.T) {
	t.Parallel()

	ptr := func(s string) *string { return &s }
	eq := func(t *testing.T, got *string, want string) {
		t.Helper()
		if got == nil {
			if want != "" {
				t.Fatalf("got nil, want %q", want)
			}
			return
		}
		if *got != want {
			t.Fatalf("got %q, want %q", *got, want)
		}
	}

	t.Run("empty incoming keeps existing", func(t *testing.T) {
		eq(t, MergeTransportNotes(ptr("Flight 6E"), "  "), "Flight 6E")
	})

	t.Run("empty existing takes incoming", func(t *testing.T) {
		incoming := "Ticket image: 01-aamod.png\nTicket id: 0198c2d1-0000-7000-8000-0000000000aa"
		eq(t, MergeTransportNotes(nil, incoming), incoming)
	})

	t.Run("replaces ticket image and adds ticket id", func(t *testing.T) {
		existing := "Flight 6E · Ticket image: old.png"
		incoming := "Ticket image: 01-aamod.png\nTicket id: 0198c2d1-0000-7000-8000-0000000000aa"
		want := "Flight 6E\nTicket image: 01-aamod.png\nTicket id: 0198c2d1-0000-7000-8000-0000000000aa"
		eq(t, MergeTransportNotes(ptr(existing), incoming), want)
	})

	t.Run("idempotent when ticket lines already present", func(t *testing.T) {
		existing := "Flight 6E\nTicket image: 01-aamod.png\nTicket id: 0198c2d1-0000-7000-8000-0000000000aa"
		incoming := "Ticket image: 01-aamod.png\nTicket id: 0198c2d1-0000-7000-8000-0000000000aa"
		eq(t, MergeTransportNotes(ptr(existing), incoming), existing)
	})

	t.Run("appends travel details that are not already in notes", func(t *testing.T) {
		existing := "Ticket image: 01-aamod.png"
		incoming := "6E 2144 BLR→CJB\nTicket image: 01-aamod.png"
		want := "6E 2144 BLR→CJB\nTicket image: 01-aamod.png"
		eq(t, MergeTransportNotes(ptr(existing), incoming), want)
	})
}

func TestPatchTransportRequestValidateNotes(t *testing.T) {
	t.Parallel()

	notes := "Ticket id: 0198c2d1-0000-7000-8000-0000000000aa"
	req := &PatchTransportRequest{Leg: "pickup", Notes: &notes}
	if err := req.Validate(); err != nil {
		t.Fatal(err)
	}

	empty := "   "
	req = &PatchTransportRequest{Leg: "pickup", Notes: &empty}
	if err := req.Validate(); err == nil {
		t.Fatal("expected at-least-one error")
	}
}
