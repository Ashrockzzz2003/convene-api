package procurement

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/approval"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	approvalrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/procurement"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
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

func (s *impl) PresignBill(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	procurementID uuid.UUID,
	req *models.PresignBillRequest,
) (models.PresignBillResponse, error) {
	var out models.PresignBillResponse
	row, err := s.requireProcurement(ctx, procurementID)
	if err != nil {
		return out, err
	}
	if !s.anyMembership(principal) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	fileName := strings.TrimSpace(req.FileName)
	fileType := strings.TrimSpace(req.FileType)
	billID := idutils.NewUUID()
	storageKey := path.Join("procurement", procurementID.String(), "bills", billID.String()+"_"+fileName)
	url, method, headers, expiresAt, err := s.store.GetProcurementRepo().PresignUpload(ctx, storageKey, fileType)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	_ = row
	return models.PresignBillResponse{
		BillID:     billID,
		StorageKey: storageKey,
		URL:        url,
		Method:     method,
		Headers:    headers,
		ExpiresAt:  expiresAt,
	}, nil
}

func (s *impl) ConfirmBill(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	procurementID uuid.UUID,
	req *models.ConfirmBillRequest,
) (models.BillDTO, error) {
	var out models.BillDTO
	row, err := s.requireProcurement(ctx, procurementID)
	if err != nil {
		return out, err
	}
	if !s.anyMembership(principal) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	fileName := strings.TrimSpace(req.FileName)
	fileType := strings.TrimSpace(req.FileType)
	storageKey := path.Join("procurement", procurementID.String(), "bills", req.BillID.String()+"_"+fileName)
	_, size, err := s.store.GetProcurementRepo().HeadObject(ctx, storageKey)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("uploaded object not found; complete PUT before confirm"))
	}
	if size > 25<<20 {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("file too large"))
	}
	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		bill, err := txs.store.GetProcurementRepo().InsertBill(ctx, repo.InsertBillParams{
			ID: req.BillID, ProcurementID: procurementID, OrgID: row.OrgID, VerticalOrgID: row.VerticalOrgID,
			FileName: fileName, FileType: fileType, StorageKey: storageKey, SizeBytes: &size,
			AmountCents: req.AmountCents, Status: models.StatusDraft, UploadedByUserID: principal.UserID,
			CreatedAt: now, UpdatedAt: now,
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if err := txs.appendTimeline(ctx, procurementID, models.TimelineBillAdded, "Bill uploaded", nil, principal.UserID, now); err != nil {
			return err
		}
		if err := txs.appendBillTimeline(ctx, bill.ID, models.TimelineCreated, "Bill uploaded", nil, principal.UserID, now); err != nil {
			return err
		}
		out, err = txs.mapBillDTO(ctx, bill)
		return err
	})
	if err == nil {
		s.log.Info(ctx, "bill.confirm",
			logger.String("operation", "ConfirmBill"),
			logger.String("bill_id", req.BillID.String()),
			logger.String("procurement_id", procurementID.String()),
			logger.String("org_id", row.OrgID.String()),
		)
	}
	return out, err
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

func (s *impl) UpdateBill(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	billID uuid.UUID,
	req *models.UpdateBillRequest,
) (models.BillDTO, error) {
	var out models.BillDTO
	bill, err := s.store.GetProcurementRepo().GetBillByID(ctx, billID)
	if err != nil || bill == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if bill.UploadedByUserID != principal.UserID && !s.canAuthorize(principal, "bill.write", &bill.OrgID) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}

	fromStatus := bill.Status
	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		updated, err := txs.store.GetProcurementRepo().UpdateBillAmount(ctx, bill.ID, req.AmountCents, now)
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if updated == nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}

		// Any edit invalidates in-flight / prior approval; withdraw the case and
		// return the bill to DRAFT so the uploader must submit again.
		if fromStatus != models.StatusDraft {
			if err := txs.approvalEngine().WithdrawCaseForEdit(ctx, approvalrepo.SubjectBill, bill.ID); err != nil {
				return err
			}
			flipped, err := txs.store.GetProcurementRepo().UpdateBillStatus(ctx, bill.ID, models.StatusDraft, fromStatus, nil, now)
			if err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
			if flipped == nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
					SetCustAppError(custerr.SetMessage("status changed concurrently"))
			}
			updated = flipped
			detail := fmt.Sprintf("%s → %s", fromStatus, models.StatusDraft)
			if err := txs.appendTimeline(ctx, bill.ProcurementID, models.TimelineStatusChanged, "Status changed", &detail, principal.UserID, now); err != nil {
				return err
			}
			if err := txs.appendBillTimeline(ctx, bill.ID, models.TimelineStatusChanged, "Status changed", &detail, principal.UserID, now); err != nil {
				return err
			}
		} else if err := txs.approvalEngine().WithdrawCaseForEdit(ctx, approvalrepo.SubjectBill, bill.ID); err != nil {
			// DRAFT may still have an OPEN case after a prior withdraw; clear chips.
			return err
		}

		if err := txs.appendTimeline(ctx, bill.ProcurementID, models.TimelineBillEdited, "Bill edited", nil, principal.UserID, now); err != nil {
			return err
		}
		if err := txs.appendBillTimeline(ctx, bill.ID, models.TimelineEdited, "Bill edited", nil, principal.UserID, now); err != nil {
			return err
		}
		out, err = txs.mapBillDTO(ctx, updated)
		return err
	})
	return out, err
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
	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		if bill.Status == models.StatusRejected {
			if err := txs.approvalEngine().ReopenCase(ctx, approvalrepo.SubjectBill, bill.ID); err != nil {
				return err
			}
		}
		vert := bill.VerticalOrgID
		_, _, err := txs.approvalEngine().OpenCase(ctx, approval.OpenCaseInput{
			PolicyKey:       approval.PolicyBillDefault,
			SubjectType:     approvalrepo.SubjectBill,
			SubjectID:       bill.ID,
			ProposerUserID:  bill.UploadedByUserID,
			Fields:          approval.SubjectFields{OrgID: bill.OrgID, VerticalOrgID: &vert},
			StageAssignees:  toStageChoices(req.StageAssignees),
			OptionalUserIDs: req.OptionalReviewerIDs,
		})
		if err != nil {
			return err
		}
		updated, err := txs.store.GetProcurementRepo().UpdateBillStatus(ctx, bill.ID, models.StatusInReview, bill.Status, nil, now)
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if updated == nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage("status changed concurrently"))
		}
		detail := fmt.Sprintf("%s → %s", bill.Status, models.StatusInReview)
		if err := txs.appendBillTimeline(ctx, bill.ID, models.TimelineStatusChanged, "Status changed", &detail, principal.UserID, now); err != nil {
			return err
		}
		out, err = txs.mapBillDTO(ctx, updated)
		return err
	})
	return out, err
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
	return s.inTx(ctx, func(txs *impl) error {
		n, err := txs.store.GetProcurementRepo().DeleteBill(ctx, billID)
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if n == 0 {
			return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage("only DRAFT bills can be deleted"))
		}
		return nil
	})
}

func (s *impl) recordBillReview(ctx context.Context, principal authmodels.AuthenticatedPrincipal, billID uuid.UUID, approve bool, reason *string) (models.BillDTO, error) {
	var out models.BillDTO
	bill, err := s.store.GetProcurementRepo().GetBillByID(ctx, billID)
	if err != nil || bill == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if approve && bill.Status != models.StatusInReview {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(fmt.Sprintf("cannot review bill from %s", bill.Status)))
	}
	if !approve && bill.Status != models.StatusInReview && bill.Status != models.StatusApproved {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(fmt.Sprintf("cannot review bill from %s", bill.Status)))
	}
	err = s.inTx(ctx, func(txs *impl) error {
		if bill.Status == models.StatusApproved {
			if err := txs.approvalEngine().ReopenCase(ctx, approvalrepo.SubjectBill, billID); err != nil {
				return err
			}
		}
		openOK := false
		if cur, err := txs.approvalEngine().CurrentMandatory(ctx, approvalrepo.SubjectBill, billID); err == nil && cur != nil && cur.OrgID != nil {
			openOK = txs.canAuthorize(principal, "procurement.approve", cur.OrgID)
		}
		global := principal.IsPlatformAdministrator || principal.IsGeneralAdmin
		overrideBy := ""
		if principal.IsPlatformAdministrator {
			overrideBy = "platform administrator"
		} else if principal.IsGeneralAdmin {
			overrideBy = "general administrator"
		}
		result, err := txs.approvalEngine().RecordDecision(ctx, approvalrepo.SubjectBill, billID, approval.DecisionInput{
			ActorUserID:      principal.UserID,
			Approve:          approve,
			Reason:           reason,
			OpenSlotEligible: openOK || principal.IsGeneralAdmin,
			PlatformOverride: global,
			OverrideBy:       overrideBy,
		})
		if err != nil {
			return err
		}
		now := nowUTC()
		detail := "review recorded"
		if approve && global {
			detail = "GLOBAL APPROVED"
		}
		if err := txs.appendBillTimeline(ctx, bill.ID, models.TimelineReviewRecorded, "Review recorded", &detail, principal.UserID, now); err != nil {
			return err
		}
		if result.GatesStatusFlip {
			to := models.StatusApproved
			var headReason *string
			if result.Rejected {
				to = models.StatusRejected
				headReason = reason
			}
			updated, err := txs.store.GetProcurementRepo().UpdateBillStatus(ctx, bill.ID, to, bill.Status, headReason, now)
			if err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
			if updated == nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
					SetCustAppError(custerr.SetMessage("status changed concurrently"))
			}
			statusDetail := fmt.Sprintf("%s → %s", bill.Status, to)
			if err := txs.appendBillTimeline(ctx, bill.ID, models.TimelineStatusChanged, "Status changed", &statusDetail, principal.UserID, now); err != nil {
				return err
			}
			out, err = txs.mapBillDTO(ctx, updated)
			return err
		}
		out, err = txs.mapBillDTO(ctx, bill)
		return err
	})
	return out, err
}
