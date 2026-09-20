package accommodation

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
	"github.com/google/uuid"
)

type Service interface {
	Stop() error
	AuthService() auth.Service

	ListPools(ctx context.Context, principal authmodels.AuthenticatedPrincipal) (models.ListPoolsResponse, error)
	CreatePool(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.CreatePoolRequest) (models.PoolDTO, error)
	GetPool(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID uuid.UUID) (models.PoolDTO, error)
	UpdatePool(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID uuid.UUID, req *models.UpdatePoolRequest) (models.PoolDTO, error)
	DeletePool(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID uuid.UUID) error

	ListRooms(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID uuid.UUID) ([]models.RoomDTO, error)
	CreateRoom(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID uuid.UUID, req *models.CreateRoomRequest) (models.RoomDTO, error)
	GetRoom(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID, roomID uuid.UUID) (models.RoomDTO, error)
	UpdateRoom(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID, roomID uuid.UUID, req *models.UpdateRoomRequest) (models.RoomDTO, error)
	DeleteRoom(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID, roomID uuid.UUID) error

	CreateBedAllotment(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID, roomID uuid.UUID, req *models.CreateBedAllotmentRequest) (models.BedAllotmentDTO, error)
	UpdateBedAllotment(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID, roomID, allotID uuid.UUID, req *models.UpdateBedAllotmentRequest) (models.BedAllotmentDTO, error)
	DeleteBedAllotment(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID, roomID, allotID uuid.UUID) error

	GetMe(ctx context.Context, principal authmodels.AuthenticatedPrincipal) (models.SelfStatusDTO, error)
	CreateRequest(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.CreateStayRequestBody) (models.SelfStatusDTO, error)
}
