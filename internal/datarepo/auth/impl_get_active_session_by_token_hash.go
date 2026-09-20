package authrepo

import (
	"context"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/jackc/pgx/v5"
)

func (r *repoImpl) GetActiveSessionByTokenHash(ctx context.Context, tokenHash string, now time.Time) (ActiveSession, error) {
	q := dbqueries.New()
	row, err := q.GetSessionForValidationByToken(ctx, r.dbtx, tokenHash)
	if err != nil {
		return ActiveSession{}, err
	}

	if row.State != "active" || row.RevokedAt.Valid || !row.IdleExpiresAt.Time.After(now) || !row.ExpiresAt.Time.After(now) {
		return ActiveSession{}, pgx.ErrNoRows
	}

	return ActiveSession{
		ID:                      row.ID,
		UserID:                  row.UserID,
		Audience:                row.Audience,
		EmailNormalized:         row.EmailNormalized,
		IsPlatformAdministrator: row.IsPlatformAdministrator,
	}, nil
}
