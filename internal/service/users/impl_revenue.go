package users

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/users"
)

func (s *impl) Revenue(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
) (models.RevenueDTO, error) {
	out := emptyRevenue()
	if err := s.authorizeRegistration(ctx, principal, models.PermRegistrationDetail); err != nil {
		return out, err
	}
	return s.loadRevenue(ctx)
}
