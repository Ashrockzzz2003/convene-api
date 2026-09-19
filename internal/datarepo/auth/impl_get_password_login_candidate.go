package authrepo

import (
	"context"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
)

func (r *repoImpl) GetPasswordLoginCandidate(ctx context.Context, email string) (PasswordLoginCandidate, error) {
	q := dbqueries.New()
	row, err := q.GetUserForPasswordLogin(ctx, r.dbtx, textutils.ToPgstring(email))
	if err != nil {
		r.log.Info(ctx, "password-login", logger.Err(err))
		return PasswordLoginCandidate{}, err
	}

	return PasswordLoginCandidate{
		UserID:       row.UserID,
		PasswordHash: row.PasswordHash.String,
		Eligible:     row.State == "active" && row.EmailVerified && row.PasswordHash.Valid,
	}, nil
}
