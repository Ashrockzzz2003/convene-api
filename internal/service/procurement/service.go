package procurement

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
	"github.com/google/uuid"
)

type Service interface {
	AuthService() auth.Service
	Stop() error

	List(ctx context.Context, principal authmodels.AuthenticatedPrincipal) ([]models.ProcurementDTO, error)
	Summary(ctx context.Context, principal authmodels.AuthenticatedPrincipal) (models.PoolSummaryDTO, error)
	Create(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.CreateProcurementRequest) (models.ProcurementDTO, error)
	Get(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) (models.ProcurementDTO, error)
	Update(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.UpdateProcurementRequest) (models.ProcurementDTO, error)
	Submit(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.SubmitProcurementRequest) (models.ProcurementDTO, error)
	Approve(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) (models.ProcurementDTO, error)
	Reject(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.RejectRequest) (models.ProcurementDTO, error)
	Cancel(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) (models.ProcurementDTO, error)
	Dispatch(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.DispatchRequest) (models.ProcurementDTO, error)
	Undispatch(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.DispatchRequest) (models.ProcurementDTO, error)

	ListComments(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) ([]models.CommentDTO, error)
	AddComment(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.CommentRequest) (models.CommentDTO, error)
	DeleteComment(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id, commentID uuid.UUID) error
	ListTimeline(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) ([]models.TimelineDTO, error)

	ListBills(ctx context.Context, principal authmodels.AuthenticatedPrincipal, procurementID uuid.UUID) ([]models.BillDTO, error)
	PresignBill(ctx context.Context, principal authmodels.AuthenticatedPrincipal, procurementID uuid.UUID, req *models.PresignBillRequest) (models.PresignBillResponse, error)
	ConfirmBill(ctx context.Context, principal authmodels.AuthenticatedPrincipal, procurementID uuid.UUID, req *models.ConfirmBillRequest) (models.BillDTO, error)
	PresignBillFile(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID, req *models.PresignBillFileRequest) (models.PresignBillFileResponse, error)
	ConfirmBillFile(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID, req *models.ConfirmBillFileRequest) (models.BillDTO, error)
	ListBillVersions(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID) (models.ListBillVersionsResponse, error)
	GetBillVersion(ctx context.Context, principal authmodels.AuthenticatedPrincipal, lineageID uuid.UUID, version int) (models.BillDTO, error)
	GetBill(ctx context.Context, principal authmodels.AuthenticatedPrincipal, billID uuid.UUID) (models.BillDTO, error)
	UpdateBill(ctx context.Context, principal authmodels.AuthenticatedPrincipal, billID uuid.UUID, req *models.UpdateBillRequest) (models.BillDTO, error)
	SubmitBill(ctx context.Context, principal authmodels.AuthenticatedPrincipal, billID uuid.UUID, req *models.SubmitProcurementRequest) (models.BillDTO, error)
	ApproveBill(ctx context.Context, principal authmodels.AuthenticatedPrincipal, billID uuid.UUID) (models.BillDTO, error)
	RejectBill(ctx context.Context, principal authmodels.AuthenticatedPrincipal, billID uuid.UUID, req *models.RejectRequest) (models.BillDTO, error)
	DeleteBill(ctx context.Context, principal authmodels.AuthenticatedPrincipal, billID uuid.UUID) error
	ListBillTimeline(ctx context.Context, principal authmodels.AuthenticatedPrincipal, billID uuid.UUID) ([]models.TimelineDTO, error)
}
