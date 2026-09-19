package authrepo

import (
	"context"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
)

func (r *repoImpl) createEmailVerificationChallenge(ctx context.Context, userID uuid.UUID, email string, challenge VerificationChallenge) error {
	q := dbqueries.New()
	return q.CreateVerification(ctx, r.dbtx, &dbqueries.CreateVerificationParams{
		ID:              challenge.ID,
		UserID:          userID,
		EmailNormalized: email,
		Identifier:      challenge.Identifier,
		Purpose:         challenge.Purpose,
		Value:           challenge.Value,
		ExpiresAt:       textutils.ToPgtime(challenge.ExpiresAt),
	})
}
