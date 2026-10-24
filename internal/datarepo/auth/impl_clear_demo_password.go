package authrepo

import (
	"context"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/google/uuid"
)

func (r *repoImpl) ClearDemoPassword(ctx context.Context, userID uuid.UUID) error {
	q := dbqueries.New()
	return q.ClearUserDemoPassword(ctx, r.dbtx, userID)
}
