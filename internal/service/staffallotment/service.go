package staffallotment

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/staffallotment"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
	"github.com/google/uuid"
)

type Service interface {
	Stop() error
	AuthService() auth.Service

	List(ctx context.Context, principal authmodels.AuthenticatedPrincipal, query models.ListStaffAllotmentsQuery) (models.ListStaffAllotmentsResponse, error)
	Get(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) (models.StaffAllotmentDTO, error)
	Create(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.CreateStaffAllotmentRequest) (models.StaffAllotmentDTO, error)
	Update(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.UpdateStaffAllotmentRequest) (models.StaffAllotmentDTO, error)
	Delete(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) error
}
