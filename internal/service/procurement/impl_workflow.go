package procurement

import (
	"context"
	"fmt"

	"github.com/IAmRiteshKoushik/convene-platform/internal/approval"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	approvalrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
	"github.com/google/uuid"
)

func (s *impl) Submit(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	req *models.SubmitProcurementRequest,
) (models.ProcurementDTO, error) {
	var out models.ProcurementDTO
	row, err := s.requireProcurement(ctx, id)
	if err != nil {
		return out, err
	}
	if row.RequestedByUserID != principal.UserID && !s.canAuthorize(principal, "procurement.write", &row.OrgID) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	if row.Status != models.StatusDraft && row.Status != models.StatusRejected {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(fmt.Sprintf("cannot submit from %s", row.Status)))
	}

	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		if row.Status == models.StatusRejected {
			if err := txs.approvalEngine().ReopenCase(ctx, approvalrepo.SubjectProcurement, row.ID); err != nil {
				return err
			}
		}
		vert := row.VerticalOrgID
		_, _, err := txs.approvalEngine().OpenCase(ctx, approval.OpenCaseInput{
			PolicyKey:       approval.PolicyProcurementDefault,
			SubjectType:     approvalrepo.SubjectProcurement,
			SubjectID:       row.ID,
			ProposerUserID:  row.RequestedByUserID,
			Fields:          approval.SubjectFields{OrgID: row.OrgID, VerticalOrgID: &vert},
			StageAssignees:  toStageChoices(req.StageAssignees),
			OptionalUserIDs: req.OptionalReviewerIDs,
		})
		if err != nil {
			return err
		}

		updated, err := txs.store.GetProcurementRepo().UpdateProcurementStatus(ctx, row.ID, models.StatusInReview, row.Status, nil, now)
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if updated == nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage("status changed concurrently"))
		}
		detail := fmt.Sprintf("%s → %s", row.Status, models.StatusInReview)
		if err := txs.appendTimeline(ctx, row.ID, models.TimelineStatusChanged, "Status changed", &detail, principal.UserID, now); err != nil {
			return err
		}
		out, err = txs.enrichProcurement(ctx, updated)
		return err
	})
	if err == nil {
		s.log.Info(ctx, "procurement.submit",
			logger.String("operation", "Submit"),
			logger.String("procurement_id", id.String()),
			logger.String("org_id", row.OrgID.String()),
			logger.String("vertical_org_id", row.VerticalOrgID.String()),
		)
	}
	return out, err
}

func (s *impl) Approve(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
) (models.ProcurementDTO, error) {
	return s.recordProcurementReview(ctx, principal, id, true, nil)
}

func (s *impl) Reject(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	req *models.RejectRequest,
) (models.ProcurementDTO, error) {
	reason := req.Reason
	return s.recordProcurementReview(ctx, principal, id, false, &reason)
}

func (s *impl) Cancel(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
) (models.ProcurementDTO, error) {
	var out models.ProcurementDTO
	row, err := s.requireProcurement(ctx, id)
	if err != nil {
		return out, err
	}
	if row.RequestedByUserID != principal.UserID && !s.canAuthorize(principal, "procurement.write", &row.OrgID) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	switch row.Status {
	case models.StatusDraft, models.StatusInReview, models.StatusRejected, models.StatusApproved:
	default:
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(fmt.Sprintf("cannot cancel from %s", row.Status)))
	}
	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		updated, err := txs.store.GetProcurementRepo().UpdateProcurementStatus(ctx, row.ID, models.StatusCancelled, row.Status, nil, now)
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if updated == nil {
			return invalidErr("status changed concurrently")
		}
		if err := txs.approvalEngine().CancelCase(ctx, approvalrepo.SubjectProcurement, row.ID); err != nil {
			return err
		}
		detail := fmt.Sprintf("%s → %s", row.Status, models.StatusCancelled)
		if err := txs.appendTimeline(ctx, row.ID, models.TimelineStatusChanged, "Status changed", &detail, principal.UserID, now); err != nil {
			return err
		}
		if hasStoredDispatch(row) {
			cleared, err := txs.clearStoredDispatch(ctx, row, principal.UserID, now, "by cancelling the spend")
			if err != nil {
				return err
			}
			updated = cleared
		}
		out, err = txs.enrichProcurement(ctx, updated)
		return err
	})
	return out, err
}

func (s *impl) recordProcurementReview(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	approve bool,
	reason *string,
) (models.ProcurementDTO, error) {
	var out models.ProcurementDTO
	row, err := s.requireProcurement(ctx, id)
	if err != nil {
		return out, err
	}
	if approve && row.Status != models.StatusInReview {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(fmt.Sprintf("cannot review from %s", row.Status)))
	}
	if !approve && row.Status != models.StatusInReview && row.Status != models.StatusApproved {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(fmt.Sprintf("cannot review from %s", row.Status)))
	}
	err = s.inTx(ctx, func(txs *impl) error {
		if row.Status == models.StatusApproved {
			if err := txs.approvalEngine().ReopenCase(ctx, approvalrepo.SubjectProcurement, id); err != nil {
				return err
			}
		}
		openOK := false
		if cur, err := txs.approvalEngine().CurrentMandatory(ctx, approvalrepo.SubjectProcurement, id); err == nil && cur != nil && cur.OrgID != nil {
			openOK = txs.canAuthorize(principal, "procurement.approve", cur.OrgID)
		}
		global := principal.IsPlatformAdministrator || principal.IsGeneralAdmin
		overrideBy := ""
		if principal.IsPlatformAdministrator {
			overrideBy = "platform administrator"
		} else if principal.IsGeneralAdmin {
			overrideBy = "general administrator"
		}
		result, err := txs.approvalEngine().RecordDecision(ctx, approvalrepo.SubjectProcurement, id, approval.DecisionInput{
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
		if err := txs.appendTimeline(ctx, row.ID, models.TimelineReviewRecorded, "Review recorded", &detail, principal.UserID, now); err != nil {
			return err
		}
		if result.GatesStatusFlip {
			to := models.StatusApproved
			var headReason *string
			if result.Rejected {
				to = models.StatusRejected
				headReason = reason
			}
			if to == models.StatusApproved {
				income, pendingPaise, dispatchedPaise, err := txs.registrationPool(ctx)
				if err != nil {
					return err
				}
				amount := int64(0)
				if row.AmountCents != nil {
					amount = *row.AmountCents
				}
				if CommitExceedsIncome(amount, pendingPaise, dispatchedPaise, income) {
					return conflictErr(incomeCapMessage())
				}
			}
			updated, err := txs.store.GetProcurementRepo().UpdateProcurementStatus(ctx, row.ID, to, row.Status, headReason, now)
			if err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
			if updated == nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
					SetCustAppError(custerr.SetMessage("status changed concurrently"))
			}
			statusDetail := fmt.Sprintf("%s → %s", row.Status, to)
			if err := txs.appendTimeline(ctx, row.ID, models.TimelineStatusChanged, "Status changed", &statusDetail, principal.UserID, now); err != nil {
				return err
			}
			if to == models.StatusRejected && hasStoredDispatch(row) {
				cleared, err := txs.clearStoredDispatch(ctx, row, principal.UserID, now, "by rejecting the spend")
				if err != nil {
					return err
				}
				updated = cleared
			}
			out, err = txs.enrichProcurement(ctx, updated)
			return err
		}
		out, err = txs.enrichProcurement(ctx, row)
		return err
	})
	if err == nil {
		op := "Reject"
		if approve {
			op = "Approve"
		}
		s.log.Info(ctx, "procurement.review",
			logger.String("operation", op),
			logger.String("procurement_id", id.String()),
			logger.String("org_id", row.OrgID.String()),
		)
	}
	return out, err
}
