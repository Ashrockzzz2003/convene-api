package staff

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/staff"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
	"github.com/google/uuid"
)

type Service interface {
	Stop() error
	AuthService() auth.Service

	List(ctx context.Context, principal authmodels.AuthenticatedPrincipal, query models.ListUsersQuery) (models.ListUsersResponse, error)
	Get(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) (models.UserDTO, error)
	Create(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.CreateUserRequest) (models.UserDTO, error)
	Update(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.UpdateUserRequest) (models.UserDTO, error)
	Delete(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) (models.DeleteUserResponse, error)
}
