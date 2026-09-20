package perms

import (
	"context"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/google/uuid"
)

type repoImpl struct {
	dbtx dbqueries.DBTX
	log  *logger.Logger
}

func NewRepo(dbtx dbqueries.DBTX, log *logger.Logger) DataRepo {
	return &repoImpl{
		dbtx: dbtx,
		log:  log.Named(literals.RepoPerms),
	}
}

func (r *repoImpl) ListPlatformRoleNames(ctx context.Context, userID uuid.UUID) ([]string, error) {
	q := dbqueries.New()
	return q.ListPlatformRoleNamesForUser(ctx, r.dbtx, userID)
}

func (r *repoImpl) ListOrgMemberships(ctx context.Context, userID uuid.UUID) ([]OrgMembership, error) {
	q := dbqueries.New()
	rows, err := q.ListOrgMembershipsForUser(ctx, r.dbtx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]OrgMembership, 0, len(rows))
	for _, row := range rows {
		out = append(out, OrgMembership{
			OrgID:   row.OrgID,
			OrgSlug: row.OrgSlug,
			Role:    row.RoleName,
		})
	}
	return out, nil
}
