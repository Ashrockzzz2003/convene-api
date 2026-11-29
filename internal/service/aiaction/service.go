package aiaction

import (
	"context"

	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/aiaction"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
	"github.com/google/uuid"
)

type Service interface {
	Stop() error
	AuthService() auth.Service
	Propose(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req models.ProposeRequest, headerContextLink string) (models.ActionDTO, error)
	List(ctx context.Context, principal authmodels.AuthenticatedPrincipal, q models.ListQuery) (models.ListActionsResponse, error)
	Get(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) (models.ActionDTO, error)
	Approve(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, sessionCookieToken string, req models.DecisionRequest) (models.ApproveResponse, error)
	Reject(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req models.DecisionRequest) (models.ActionDTO, error)
	Cancel(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req models.DecisionRequest) (models.ActionDTO, error)
	CreateUpload(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req models.CreateUploadRequest) (models.UploadDTO, error)
	ListUploads(ctx context.Context, principal authmodels.AuthenticatedPrincipal, q models.ListUploadsQuery) (models.ListUploadsResponse, error)
	GetUpload(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) (models.UploadDownloadDTO, error)
}
