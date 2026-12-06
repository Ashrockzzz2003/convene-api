package accommodation

import (
	"testing"
	"time"

	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	"github.com/google/uuid"
)

func TestPeakOccupancySequentialStays(t *testing.T) {
	d := func(day int) time.Time {
		return time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)
	}
	allots := []repo.Allotment{
		{CheckInAt: d(1), CheckOutAt: d(3)},
		{CheckInAt: d(3), CheckOutAt: d(7)},
	}
	if got := peakOccupancy(allots); got != 1 {
		t.Fatalf("sequential 1-3 then 3-7: want peak 1, got %d", got)
	}
	allots = append(allots, repo.Allotment{CheckInAt: d(2), CheckOutAt: d(4)})
	if got := peakOccupancy(allots); got != 2 {
		t.Fatalf("added overlapping 2-4: want peak 2, got %d", got)
	}
}

func TestCheckRoomFitsWindow(t *testing.T) {
	d := func(day int) time.Time {
		return time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)
	}
	idA := uuid.New()
	idB := uuid.New()

	room101 := []repo.Allotment{
		{ID: idA, GuestName: "Guest A", GuestEmail: "a@example.com", CheckInAt: d(3), CheckOutAt: d(5)},
		{ID: idB, GuestName: "Guest B", GuestEmail: "b@example.com", CheckInAt: d(5), CheckOutAt: d(7)},
	}

	// Extending Guest A earlier to Dec 2-5 fits (touching Guest B at Dec 5).
	if ok, clashes := checkRoomFitsWindow(room101, 1, idA, d(2), d(5)); !ok || len(clashes) != 0 {
		t.Fatalf("earlier widen Dec 2-5 should fit: ok=%v clashes=%+v", ok, clashes)
	}

	// Extending Guest A later to Dec 3-7 clashes with Guest B in a 1-bed room.
	ok, clashes := checkRoomFitsWindow(room101, 1, idA, d(3), d(7))
	if ok {
		t.Fatal("later widen Dec 3-7 must not fit in 1-bed room occupied by Guest B on Dec 5-7")
	}
	if len(clashes) != 1 || clashes[0].ID != idB {
		t.Fatalf("want clash with Guest B (%s), got %+v", idB, clashes)
	}

	// In a 2-bed room with sequential stays (Dec 1-3 and Dec 5-7), a new stay
	// spanning Dec 2-6 has peak 2 and fits cleanly.
	twoBed := []repo.Allotment{
		{ID: idA, GuestName: "Guest A", GuestEmail: "a@example.com", CheckInAt: d(1), CheckOutAt: d(3)},
		{ID: idB, GuestName: "Guest B", GuestEmail: "b@example.com", CheckInAt: d(5), CheckOutAt: d(7)},
	}
	if ok, clashes := checkRoomFitsWindow(twoBed, 2, uuid.Nil, d(2), d(6)); !ok || len(clashes) != 0 {
		t.Fatalf("2-bed room with sequential stays should fit Dec 2-6: ok=%v clashes=%+v", ok, clashes)
	}

	// A third concurrent stay on Dec 2-3 exceeds capacity 2 and reports clashes.
	twoBedFull := append(twoBed, repo.Allotment{ID: uuid.New(), GuestName: "Guest C", GuestEmail: "c@example.com", CheckInAt: d(2), CheckOutAt: d(6)})
	ok, clashes = checkRoomFitsWindow(twoBedFull, 2, uuid.Nil, d(2), d(4))
	if ok || len(clashes) != 2 {
		t.Fatalf("3rd overlapping stay in 2-bed room should clash with 2 stays: ok=%v clashes=%+v", ok, clashes)
	}

	// Non-overlapping stays earlier in the week do not block a clean later window.
	unrelatedOverbook := []repo.Allotment{
		{ID: idA, GuestName: "Guest A", GuestEmail: "a@example.com", CheckInAt: d(1), CheckOutAt: d(3)},
		{ID: idB, GuestName: "Guest B", GuestEmail: "b@example.com", CheckInAt: d(1), CheckOutAt: d(3)},
	}
	if ok, clashes := checkRoomFitsWindow(unrelatedOverbook, 1, uuid.Nil, d(5), d(7)); !ok || len(clashes) != 0 {
		t.Fatalf("unrelated earlier overbook should not block Dec 5-7: ok=%v clashes=%+v", ok, clashes)
	}
}

func TestInferAmendmentType(t *testing.T) {
	d := func(day int) time.Time {
		return time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)
	}
	nonACSharing := &repo.Room{ID: uuid.New(), Number: "101", Capacity: 2, AC: false, AttachedBathroom: true}
	nonACSharing2 := &repo.Room{ID: uuid.New(), Number: "102", Capacity: 2, AC: false, AttachedBathroom: true}
	acPrivate := &repo.Room{ID: uuid.New(), Number: "201", Capacity: 1, AC: true, AttachedBathroom: true}

	if got := inferAmendmentType(nonACSharing, nonACSharing, d(3), d(5), d(3), d(7)); got != "EXTENDED" {
		t.Fatalf("same room longer stay: want EXTENDED, got %s", got)
	}
	if got := inferAmendmentType(nonACSharing, acPrivate, d(3), d(5), d(3), d(5)); got != "UPGRADED" {
		t.Fatalf("upgrade room same dates: want UPGRADED, got %s", got)
	}
	if got := inferAmendmentType(nonACSharing, acPrivate, d(3), d(5), d(3), d(7)); got != "EXTENDED_AND_UPGRADED" {
		t.Fatalf("upgrade room + longer stay: want EXTENDED_AND_UPGRADED, got %s", got)
	}
	if got := inferAmendmentType(nonACSharing, nonACSharing2, d(3), d(5), d(3), d(5)); got != "MOVED" {
		t.Fatalf("lateral room move: want MOVED, got %s", got)
	}
	if got := inferAmendmentType(nonACSharing, nonACSharing, d(3), d(7), d(3), d(5)); got != "SHORTENED" {
		t.Fatalf("shorter stay: want SHORTENED, got %s", got)
	}
	if got := inferAmendmentType(nonACSharing, nonACSharing, d(3), d(5), d(3), d(5)); got != "UPDATED" {
		t.Fatalf("notes-only edit: want UPDATED, got %s", got)
	}
}
