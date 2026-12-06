package acmcompute

import (
	"testing"
	"time"
)

func TestMapMentees_PrefersUserEmailAndSkipsBlank(t *testing.T) {
	t.Parallel()
	created := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	updated := created.Add(time.Hour)
	country := "India"
	blank := "  "
	got := MapMentees([]menteeRow{
		{
			UserID:      "u-empty",
			Name:        "Skip",
			UserEmail:   "  ",
			FormEmail:   blank,
			Whatsapp:    "1",
			FirstTime:   true,
			Affiliation: "X",
			Role:        "Student",
			Goal:        "Learn",
			CreatedAt:   created,
			UpdatedAt:   updated,
		},
		{
			UserID:      "u-ada",
			Name:        "Ada",
			UserEmail:   "Ada@Example.com",
			FormEmail:   "form@example.com",
			Whatsapp:    "+91000",
			Country:     &country,
			FirstTime:   true,
			Affiliation: "Amrita",
			Role:        "Faculty",
			Goal:        "Help students",
			CreatedAt:   created,
			UpdatedAt:   updated,
		},
		{
			UserID:      "u-form",
			Name:        "Form Only",
			UserEmail:   "",
			FormEmail:   " Form@Example.com ",
			Whatsapp:    "+91111",
			FirstTime:   false,
			Affiliation: "SRM",
			Role:        "Student",
			Goal:        "Network",
			CreatedAt:   created,
			UpdatedAt:   updated,
		},
		{
			UserID:      "u-ada-2",
			Name:        "Ada Two",
			UserEmail:   "ada@example.com",
			FormEmail:   "other@example.com",
			Whatsapp:    "+92222",
			FirstTime:   false,
			Affiliation: "UNSW",
			Role:        "Industry",
			Goal:        "Mentor",
			CreatedAt:   created,
			UpdatedAt:   updated,
		},
	})
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2: %+v", len(got), got)
	}
	if got[0].Email != "ada@example.com" || got[0].Name != "Ada Two" || got[0].Role != "Industry" {
		t.Fatalf("later duplicate should win: %+v", got[0])
	}
	if got[0].WhatsApp != "+92222" || got[0].FirstTime {
		t.Fatalf("collapsed fields: %+v", got[0])
	}
	if got[1].Email != "form@example.com" || got[1].Name != "Form Only" {
		t.Fatalf("form email fallback: %+v", got[1])
	}
	if got[1].FirstTime {
		t.Fatalf("first_time: %+v", got[1])
	}
}
