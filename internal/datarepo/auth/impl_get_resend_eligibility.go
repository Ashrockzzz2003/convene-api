package authrepo

import (
	"context"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
)

func (r *repoImpl) GetResendEligibility(ctx context.Context, email string) (ResendResult, error) {
	q := dbqueries.New()
	row, err := q.GetUserForEmailVerificationResend(ctx, r.dbtx, textutils.ToPgstring(email))
	if err != nil {
		return ResendResult{}, err
	}

	return ResendResult{
		UserID:          row.UserID,
		EmailNormalized: row.EmailNormalized.String,
		Eligible:        row.State == "active" && !row.EmailVerified,
	}, nil
}
