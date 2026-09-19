package authrepo

import (
	"context"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
)

func (r *repoImpl) ReplaceEmailVerificationChallenge(ctx context.Context, userID uuid.UUID, email string, challenge VerificationChallenge, replacedAt time.Time) error {
	q := dbqueries.New()

	if err := q.InvalidateUnconsumedVerifications(ctx, r.dbtx, &dbqueries.InvalidateUnconsumedVerificationsParams{
		UserID:             userID,
		Identifier:         challenge.Identifier,
		Purpose:            challenge.Purpose,
		InvalidatedAt:      textutils.ToPgtime(replacedAt),
		InvalidationReason: textutils.ToPgstring("resend"),
	}); err != nil {
		return err
	}

	return r.createEmailVerificationChallenge(ctx, userID, email, challenge)
}
