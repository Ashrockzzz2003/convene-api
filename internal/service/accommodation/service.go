package accommodation

import (
	"context"

	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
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
	MoveRoom(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID, roomID uuid.UUID, req *models.MoveRoomRequest) (models.RoomDTO, error)
	DeleteRoom(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID, roomID uuid.UUID) error

	ListAssignCandidates(ctx context.Context, principal authmodels.AuthenticatedPrincipal) (models.AssignCandidatesResponse, error)

	CreateBedAllotment(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID, roomID uuid.UUID, req *models.CreateBedAllotmentRequest) (models.BedAllotmentDTO, error)
	UpdateBedAllotment(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID, roomID, allotID uuid.UUID, req *models.UpdateBedAllotmentRequest) (models.BedAllotmentDTO, error)
	DeleteBedAllotment(ctx context.Context, principal authmodels.AuthenticatedPrincipal, poolID, roomID, allotID uuid.UUID) error

	GetMe(ctx context.Context, principal authmodels.AuthenticatedPrincipal) (models.SelfStatusDTO, error)
	CreateRequest(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.CreateStayRequestBody) (models.SelfStatusDTO, error)

	// Partner surface: API-key authenticated, no user principal.
	PartnerAvailability(ctx context.Context, q models.AvailabilityQuery) (models.AvailabilityResponse, error)
	PartnerAllocate(ctx context.Context, req *models.PartnerAllocateRequest) (models.PartnerAllocationDTO, error)
	PartnerVerify(ctx context.Context, allotID uuid.UUID, req *models.PartnerVerifyRequest) (models.PartnerAllocationDTO, error)
	PartnerUpdateAllocation(ctx context.Context, allotID uuid.UUID, req *models.PartnerUpdateAllocationRequest) (models.PartnerAllocationDTO, error)
	PartnerGetAllocation(ctx context.Context, allotID uuid.UUID) (models.PartnerAllocationDTO, error)
	PartnerGetAllocationByEmail(ctx context.Context, guestEmail string) (models.PartnerAllocationsResponse, error)
}
