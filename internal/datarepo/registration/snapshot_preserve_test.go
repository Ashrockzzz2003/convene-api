package registrationrepo

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/jackc/pgx/v5"
)

func TestReplaceSnapshotPreservesDeskColumns(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" || os.Getenv("RUN_LIVE_DB") != "1" {
		t.Skip("set RUN_LIVE_DB=1 and DATABASE_URL to run")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close(ctx) })

	log, err := logger.New("desk-test", "dev", "error", false)
	if err != nil {
		t.Fatal(err)
	}
	repo := NewRepo(conn, log)

	rows, err := repo.List(ctx, ListParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("expected snapshot rows")
	}
	keep := rows[0]
	if keep.KitIssuedAt == nil {
		now := time.Now().UTC()
		updated, err := repo.UpdateDesk(ctx, keep.EmailNormalized, keep.PresentAt, keep.PresentByUserID, &now, keep.KitIssuedByUserID)
		if err != nil {
			t.Fatal(err)
		}
		if updated == nil || updated.KitIssuedAt == nil {
			t.Fatal("failed to stamp kit on keep row")
		}
		keep = *updated
		for i, row := range rows {
			if row.EmailNormalized == keep.EmailNormalized {
				rows[i] = keep
			}
		}
	}

	dropEmail := "desk-drop-test@example.com"
	_, err = conn.Exec(ctx, `
INSERT INTO conference_registration (
  email_normalized, name, affiliation, category, status, synced_at,
  present_at, kit_issued_at
) VALUES ($1, 'Drop Me', '', 'Attendee', 'done', now(), now(), now())
ON CONFLICT (email_normalized) DO UPDATE
SET present_at = EXCLUDED.present_at, kit_issued_at = EXCLUDED.kit_issued_at
`, dropEmail)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = conn.Exec(context.Background(), `DELETE FROM conference_registration WHERE email_normalized = $1`, dropEmail)
	})

	originalName := keep.Name
	for i, row := range rows {
		if row.EmailNormalized == keep.EmailNormalized {
			rows[i].Name = originalName + " (synced)"
			break
		}
	}

	rev, err := repo.GetRevenue(ctx)
	if err != nil || rev == nil {
		t.Fatalf("revenue: %v", err)
	}
	mentees, err := repo.ListMentees(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.ReplaceSnapshot(ctx, rows, mentees, rev.Payload, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}

	dropped, err := repo.GetByEmail(ctx, dropEmail)
	if err != nil {
		t.Fatal(err)
	}
	if dropped != nil {
		t.Fatal("dropped ACM email should be deleted")
	}
	got, err := repo.GetByEmail(ctx, keep.EmailNormalized)
	if err != nil || got == nil {
		t.Fatalf("keep row: %v", err)
	}
	if got.KitIssuedAt == nil {
		t.Fatal("sync wiped kit_issued")
	}
	if keep.PresentAt == nil && got.PresentAt != nil {
		t.Fatal("sync invented present")
	}
	if keep.PresentAt != nil && got.PresentAt == nil {
		t.Fatal("sync wiped present")
	}
	if got.IsMentee != keep.IsMentee {
		t.Fatalf("sync changed mentee tag: got %v want %v", got.IsMentee, keep.IsMentee)
	}
	if got.Name != originalName+" (synced)" {
		t.Fatalf("name not upserted: %q", got.Name)
	}

	// Restore ACM name so the local roster is not left dirty.
	for i, row := range rows {
		if row.EmailNormalized == keep.EmailNormalized {
			rows[i].Name = originalName
		}
	}
	if err := repo.ReplaceSnapshot(ctx, rows, mentees, rev.Payload, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
}
