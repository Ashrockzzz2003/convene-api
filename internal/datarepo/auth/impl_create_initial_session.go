package authrepo

import (
	"context"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
)

func (r *repoImpl) CreateInitialSession(ctx context.Context, session InitialSession, issuedAt time.Time) error {
	q := dbqueries.New()
	return q.CreateSession(ctx, r.dbtx, &dbqueries.CreateSessionParams{
		ID:            session.ID,
		UserID:        session.UserID,
		Identifier:    session.Identifier,
		Token:         session.TokenHash,
		Audience:      session.Audience,
		IdleExpiresAt: textutils.ToPgtime(session.IdleExpiresAt),
		ExpiresAt:     textutils.ToPgtime(session.ExpiresAt),
		LastSeenAt:    textutils.ToPgtime(issuedAt),
	})
}
