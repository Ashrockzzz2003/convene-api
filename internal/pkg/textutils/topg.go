package textutils

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func ToPgtime(t time.Time) pgtype.Timestamp {
	return pgtype.Timestamp{Time: t.UTC(), Valid: true}
}

func ToPgstring(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: true}
}
