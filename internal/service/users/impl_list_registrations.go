package users

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/users"
)

func (s *impl) ListRegistrations(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	q models.ListRegistrationsQuery,
) (models.ListRegistrationsResponse, error) {
	orgID, err := s.registrationOrgID(ctx)
	if err != nil {
		return models.ListRegistrationsResponse{}, err
	}
	if err := s.allowRegistration(principal, models.PermRegistrationRead, orgID); err != nil {
		return models.ListRegistrationsResponse{}, err
	}
	detail := s.allowRegistration(principal, models.PermRegistrationDetail, orgID) == nil
	desk := s.allowRegistration(principal, models.PermRegistrationDesk, orgID) == nil
	return s.loadRegistrations(ctx, q, detail, desk)
}
