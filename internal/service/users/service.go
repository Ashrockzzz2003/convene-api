package users

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/users"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
)

type Service interface {
	Stop() error
	AuthService() auth.Service

	ListRegistrations(ctx context.Context, principal authmodels.AuthenticatedPrincipal, q models.ListRegistrationsQuery) (models.ListRegistrationsResponse, error)
	ListMentees(ctx context.Context, principal authmodels.AuthenticatedPrincipal, q models.ListMenteesQuery) (models.ListMenteesResponse, error)
	PatchDesk(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.PatchRegistrationDeskRequest) (models.RegistrationDTO, error)
	Revenue(ctx context.Context, principal authmodels.AuthenticatedPrincipal) (models.RevenueDTO, error)
	SyncRegistrations(ctx context.Context, principal authmodels.AuthenticatedPrincipal) (models.SyncReportDTO, error)
}
