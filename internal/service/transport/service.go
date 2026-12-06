package transport

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/transport"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
	"github.com/google/uuid"
)

type Service interface {
	Stop() error
	AuthService() auth.Service

	List(ctx context.Context, principal authmodels.AuthenticatedPrincipal, query models.ListTransportQuery) (models.ListTransportRequestsResponse, error)
	Get(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) (models.TransportRequestDTO, error)
	CreateDesk(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.CreateTransportRequestBody) (models.TransportRequestDTO, error)
	Allot(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.AllotTransportRequest) (models.TransportRequestDTO, error)
	Patch(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.PatchTransportRequest) (models.TransportRequestDTO, error)
	GetSelf(ctx context.Context, principal authmodels.AuthenticatedPrincipal) (*models.TransportRequestDTO, error)
	CreateSelf(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.CreateTransportRequestBody) (models.TransportRequestDTO, error)
	PatchSelf(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.PatchTransportRequest) (models.TransportRequestDTO, error)
	CreateChangeRequest(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.CreateChangeRequestBody) (models.TransportRequestDTO, error)
	DeleteChangeRequest(ctx context.Context, principal authmodels.AuthenticatedPrincipal, leg string) (models.TransportRequestDTO, error)
	ListNotifications(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) (models.ListTransportNotificationsResponse, error)
	CreateNotification(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.CreateTransportNotificationRequest) (models.TransportNotificationDTO, error)
}
