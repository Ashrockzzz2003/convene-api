package poster

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/poster"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
	"github.com/google/uuid"
)

type Service interface {
	Stop() error
	AuthService() auth.Service

	List(ctx context.Context, principal authmodels.AuthenticatedPrincipal, query models.ListPostersQuery) (models.ListPostersResponse, error)
	Create(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.CreatePosterRequest) (models.PosterDTO, error)
	Get(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID) (models.PosterDTO, error)
	Update(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID, req *models.UpdatePosterRequest) (models.PosterDTO, error)

	Submit(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID) (models.PosterDTO, error)
	Approve(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID) (models.PosterDTO, error)
	Reject(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID, req *models.RejectPosterRequest) (models.PosterDTO, error)
	Cancel(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID) (models.PosterDTO, error)

	ListVersions(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID) (models.ListVersionsResponse, error)
	GetVersion(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID, version int) (models.PosterDTO, error)

	ListComments(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID) (models.ListCommentsResponse, error)
	CreateComment(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID, req *models.CreateCommentRequest) (models.CommentDTO, error)
	ListTimeline(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID) (models.ListTimelineResponse, error)

	PresignAttachment(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID, req *models.PresignAttachmentRequest) (models.PresignAttachmentResponse, error)
	ConfirmAttachment(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID, req *models.ConfirmAttachmentRequest) (models.PosterDTO, error)
	GetAttachmentDownload(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID, attachmentID uuid.UUID) (models.AttachmentDownloadDTO, error)

	AddReviewers(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID, req *models.AddReviewersRequest) (models.PosterDTO, error)
	RemoveReviewer(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID, userID uuid.UUID) (models.PosterDTO, error)
	SearchPeople(ctx context.Context, principal authmodels.AuthenticatedPrincipal, q string) (models.SearchPeopleResponse, error)
}
