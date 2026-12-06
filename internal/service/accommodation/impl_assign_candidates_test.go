package accommodation

import (
	"testing"

	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
)

func TestSortAssignCandidates_OrganizersFirstThenName(t *testing.T) {
	rows := []models.AssignCandidateDTO{
		{Email: "b@x.com", Name: "Bina", Category: "Faculty"},
		{Email: "z@x.com", Name: "Zara", Category: "Organizer"},
		{Email: "a@x.com", Name: "Ada", Category: "Organizer"},
		{Email: "c@x.com", Name: "Cara", Category: "Students"},
	}
	sortAssignCandidates(rows)
	got := []string{rows[0].Email, rows[1].Email, rows[2].Email, rows[3].Email}
	want := []string{"a@x.com", "z@x.com", "b@x.com", "c@x.com"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order: %v want %v", got, want)
		}
	}
}
