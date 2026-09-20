package procurement

import (
	"bytes"
	"context"
	"fmt"
	"path"

	"github.com/IAmRiteshKoushik/convene-platform/internal/approval"
	approvalrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/procurement"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

func (s *impl) ListBills(ctx context.Context, principal authmodels.AuthenticatedPrincipal, procurementID uuid.UUID) ([]models.BillDTO, error) {
	row, err := s.requireProcurement(ctx, procurementID)
	if err != nil {
		return nil, err
	}
	if err := s.authorizeRead(principal, row); err != nil {
		return nil, err
	}
	bills, err := s.store.GetProcurementRepo().ListBillsByProcurementID(ctx, procurementID)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	out := make([]models.BillDTO, 0, len(bills))
	for i := range bills {
		b, err := s.mapBillDTO(ctx, &bills[i])
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}

func (s *impl) UploadBill(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	procurementID uuid.UUID,
	fileName, fileType string,
	amountCents *int64,
	body []byte,
) (models.BillDTO, error) {
	var out models.BillDTO
	row, err := s.requireProcurement(ctx, procurementID)
	if err != nil {
		return out, err
	}
	if !s.anyMembership(principal) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	if fileName == "" || fileType == "" {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("file_name and file_type required"))
	}
	billID := idutils.NewUUID()
	storageKey := path.Join("procurement", procurementID.String(), "bills", billID.String()+"_"+fileName)
	size := int64(len(body))
	if _, err := s.store.GetProcurementRepo().UploadObject(ctx, storageKey, fileType, bytes.NewReader(body)); err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	now := nowUTC()
	bill, err := s.store.GetProcurementRepo().InsertBill(ctx, repo.InsertBillParams{
		ID: billID, ProcurementID: procurementID, OrgID: row.OrgID, VerticalOrgID: row.VerticalOrgID,
		FileName: fileName, FileType: fileType, StorageKey: storageKey, SizeBytes: &size,
		AmountCents: amountCents, Status: models.StatusDraft, UploadedByUserID: principal.UserID,
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	_ = s.appendTimeline(ctx, procurementID, models.TimelineBillAdded, "Bill uploaded", nil, principal.UserID, now)
	return s.mapBillDTO(ctx, bill)
}

func (s *impl) GetBill(ctx context.Context, principal authmodels.AuthenticatedPrincipal, billID uuid.UUID) (models.BillDTO, error) {
	var out models.BillDTO
	bill, err := s.store.GetProcurementRepo().GetBillByID(ctx, billID)
	if err != nil || bill == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	row, err := s.requireProcurement(ctx, bill.ProcurementID)
	if err != nil {
		return out, err
	}
	if err := s.authorizeRead(principal, row); err != nil {
		return out, err
	}
	return s.mapBillDTO(ctx, bill)
}

func (s *impl) SubmitBill(ctx context.Context, principal authmodels.AuthenticatedPrincipal, billID uuid.UUID, req *models.SubmitProcurementRequest) (models.BillDTO, error) {
	var out models.BillDTO
	bill, err := s.store.GetProcurementRepo().GetBillByID(ctx, billID)
	if err != nil || bill == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if bill.UploadedByUserID != principal.UserID && !s.canAuthorize(principal, "bill.write", &bill.OrgID) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	if bill.Status != models.StatusDraft && bill.Status != models.StatusRejected {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(fmt.Sprintf("cannot submit bill from %s", bill.Status)))
	}
	vert := bill.VerticalOrgID
	_, _, err = s.approvalEngine().OpenCase(ctx, approval.OpenCaseInput{
		PolicyKey:       approval.PolicyBillDefault,
		SubjectType:     approvalrepo.SubjectBill,
		SubjectID:       bill.ID,
		ProposerUserID:  bill.UploadedByUserID,
		Fields:          approval.SubjectFields{OrgID: bill.OrgID, VerticalOrgID: &vert},
		StageAssignees:  toStageChoices(req.StageAssignees),
		OptionalUserIDs: req.OptionalReviewerIDs,
	})
	if err != nil {
		return out, err
	}
	now := nowUTC()
	updated, err := s.store.GetProcurementRepo().UpdateBillStatus(ctx, bill.ID, models.StatusInReview, nil, now)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	return s.mapBillDTO(ctx, updated)
}

func (s *impl) ApproveBill(ctx context.Context, principal authmodels.AuthenticatedPrincipal, billID uuid.UUID) (models.BillDTO, error) {
	return s.recordBillReview(ctx, principal, billID, true, nil)
}

func (s *impl) RejectBill(ctx context.Context, principal authmodels.AuthenticatedPrincipal, billID uuid.UUID, req *models.RejectRequest) (models.BillDTO, error) {
	reason := req.Reason
	return s.recordBillReview(ctx, principal, billID, false, &reason)
}

func (s *impl) DeleteBill(ctx context.Context, principal authmodels.AuthenticatedPrincipal, billID uuid.UUID) error {
	bill, err := s.store.GetProcurementRepo().GetBillByID(ctx, billID)
	if err != nil || bill == nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if bill.UploadedByUserID != principal.UserID && !s.canAuthorize(principal, "bill.write", &bill.OrgID) {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	n, err := s.store.GetProcurementRepo().DeleteBill(ctx, billID)
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if n == 0 {
		return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("only DRAFT bills can be deleted"))
	}
	return nil
}

func (s *impl) recordBillReview(ctx context.Context, principal authmodels.AuthenticatedPrincipal, billID uuid.UUID, approve bool, reason *string) (models.BillDTO, error) {
	var out models.BillDTO
	bill, err := s.store.GetProcurementRepo().GetBillByID(ctx, billID)
	if err != nil || bill == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if bill.Status != models.StatusInReview {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(fmt.Sprintf("cannot review bill from %s", bill.Status)))
	}
	openOK := false
	if cur, err := s.approvalEngine().CurrentMandatory(ctx, approvalrepo.SubjectBill, billID); err == nil && cur != nil && cur.OrgID != nil {
		openOK = s.canAuthorize(principal, "procurement.approve", cur.OrgID)
	}
	result, err := s.approvalEngine().RecordDecision(ctx, approvalrepo.SubjectBill, billID, approval.DecisionInput{
		ActorUserID:      principal.UserID,
		Approve:          approve,
		Reason:           reason,
		OpenSlotEligible: openOK,
		PlatformOverride: principal.IsPlatformAdministrator,
	})
	if err != nil {
		return out, err
	}
	if result.GatesStatusFlip {
		to := models.StatusApproved
		var headReason *string
		if result.Rejected {
			to = models.StatusRejected
			headReason = reason
		}
		updated, err := s.store.GetProcurementRepo().UpdateBillStatus(ctx, bill.ID, to, headReason, nowUTC())
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		return s.mapBillDTO(ctx, updated)
	}
	return s.mapBillDTO(ctx, bill)
}
