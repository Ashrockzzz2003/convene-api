package authrepo

import (
	"context"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
)

func (r *repoImpl) UpdatePasswordHash(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	q := dbqueries.New()
	return q.UpdateAuthIdentityPasswordHash(ctx, r.dbtx, &dbqueries.UpdateAuthIdentityPasswordHashParams{
		UserID:       userID,
		PasswordHash: textutils.ToPgstring(passwordHash),
	})
}
