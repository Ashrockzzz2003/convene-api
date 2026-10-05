package accommodation

import (
	"testing"
	"time"

	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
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
