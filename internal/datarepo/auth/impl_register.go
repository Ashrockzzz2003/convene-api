package authrepo

import (
	"context"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
)

func (r *repoImpl) Register(ctx context.Context, registration Registration) error {
	q := dbqueries.New()
	if _, err := q.CreateUserAccount(ctx, r.dbtx, &dbqueries.CreateUserAccountParams{
		ID:              registration.UserID,
		Name:            registration.Name,
		EmailNormalized: registration.EmailNormalized,
	}); err != nil {
		return err
	}

	if _, err := q.CreateEmailPasswordIdentity(ctx, r.dbtx, &dbqueries.CreateEmailPasswordIdentityParams{
		ID:           registration.IdentityID,
		UserID:       registration.UserID,
		PasswordHash: textutils.ToPgstring(registration.PasswordHash),
	}); err != nil {
		return err
	}

	return r.createEmailVerificationChallenge(ctx, registration.UserID, registration.EmailNormalized, registration.Challenge)
}
