package authrepo

import (
	"context"
	"errors"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/jackc/pgx/v5"
)

func (r *repoImpl) GetUserByEmailNormalized(ctx context.Context, normalizedEmail string) (*UserByEmail, error) {
	q := dbqueries.New()
	row, err := q.GetUserByEmailNormalized(ctx, r.dbtx, normalizedEmail)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &UserByEmail{
		ID:              row.ID,
		Name:            row.Name,
		EmailNormalized: row.EmailNormalized,
		EmailVerified:   row.EmailVerified,
		State:           row.State,
	}, nil
}

func (r *repoImpl) ProvisionVerifiedUser(ctx context.Context, p ProvisionVerifiedUserParams) error {
	q := dbqueries.New()
	if _, err := q.CreateVerifiedUserAccount(ctx, r.dbtx, &dbqueries.CreateVerifiedUserAccountParams{
		ID:              p.UserID,
		Name:            p.Name,
		EmailNormalized: p.EmailNormalized,
	}); err != nil {
		return err
	}
	if _, err := q.CreateEmailPasswordIdentity(ctx, r.dbtx, &dbqueries.CreateEmailPasswordIdentityParams{
		ID:           p.IdentityID,
		UserID:       p.UserID,
		PasswordHash: textutils.ToPgstring(p.PasswordHash),
	}); err != nil {
		return err
	}
	return nil
}
