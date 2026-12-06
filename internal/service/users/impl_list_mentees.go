package users

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/users"
)

func (s *impl) ListMentees(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	q models.ListMenteesQuery,
) (models.ListMenteesResponse, error) {
	out := models.ListMenteesResponse{Mentees: []models.MenteeDTO{}}
	orgID, err := s.registrationOrgID(ctx)
	if err != nil {
		return out, err
	}
	if err := s.allowRegistration(principal, models.PermRegistrationRead, orgID); err != nil {
		return out, err
	}
	repo := s.store.GetRegistrationRepo()
	snap, err := repo.GetRevenue(ctx)
	if err != nil {
		return out, internalErr(err)
	}
	if snap == nil {
		return out, snapshotMissing()
	}
	rows, err := repo.ListMentees(ctx, q.Q)
	if err != nil {
		return out, internalErr(err)
	}
	for _, row := range rows {
		out.Mentees = append(out.Mentees, menteeDTO(row))
	}
	return out, nil
}
