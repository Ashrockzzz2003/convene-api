package statusupdate

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/statusupdate"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
	"github.com/google/uuid"
)

type Service interface {
	Stop() error
	AuthService() auth.Service

	List(ctx context.Context, principal authmodels.AuthenticatedPrincipal, query models.ListStatusUpdatesQuery) (models.ListStatusUpdatesResponse, error)
	Get(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) (models.StatusUpdateDTO, error)
	Create(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.CreateStatusUpdateRequest) (models.StatusUpdateDTO, error)
	Update(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.UpdateStatusUpdateRequest) (models.StatusUpdateDTO, error)
	Delete(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) error
}
