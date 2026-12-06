package authrepo

import (
	"context"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
)

func (r *repoImpl) ConsumePasswordReset(ctx context.Context, challenge VerificationChallenge, consumedAt time.Time) (uuid.UUID, error) {
	q := dbqueries.New()
	row, err := q.ConsumeVerificationByValue(ctx, r.dbtx, &dbqueries.ConsumeVerificationByValueParams{
		Identifier: challenge.Identifier,
		Purpose:    challenge.Purpose,
		Value:      challenge.Value,
		ConsumedAt: textutils.ToPgtime(consumedAt),
	})
	if err != nil {
		return uuid.Nil, err
	}
	if err := q.InvalidateUnconsumedVerifications(ctx, r.dbtx, &dbqueries.InvalidateUnconsumedVerificationsParams{
		UserID:             row.UserID,
		Identifier:         challenge.Identifier,
		Purpose:            challenge.Purpose,
		InvalidatedAt:      textutils.ToPgtime(consumedAt),
		InvalidationReason: textutils.ToPgstring("password_reset"),
	}); err != nil {
		return uuid.Nil, err
	}
	return row.UserID, nil
}
