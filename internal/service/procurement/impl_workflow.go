package procurement

import (
	"context"
	"fmt"

	"github.com/IAmRiteshKoushik/convene-platform/internal/approval"
	approvalrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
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

	vert := row.VerticalOrgID
	_, _, err = s.approvalEngine().OpenCase(ctx, approval.OpenCaseInput{
		PolicyKey:       approval.PolicyProcurementDefault,
		SubjectType:     approvalrepo.SubjectProcurement,
		SubjectID:       row.ID,
		ProposerUserID:  row.RequestedByUserID,
		Fields:          approval.SubjectFields{OrgID: row.OrgID, VerticalOrgID: &vert},
		StageAssignees:  toStageChoices(req.StageAssignees),
		OptionalUserIDs: req.OptionalReviewerIDs,
	})
	if err != nil {
		return out, err
	}

	now := nowUTC()
	updated, err := s.store.GetProcurementRepo().UpdateProcurementStatus(ctx, row.ID, models.StatusInReview, nil, now)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	detail := fmt.Sprintf("%s → %s", row.Status, models.StatusInReview)
	if err := s.appendTimeline(ctx, row.ID, models.TimelineStatusChanged, "Status changed", &detail, principal.UserID, now); err != nil {
		return out, err
	}
	return s.enrichProcurement(ctx, updated)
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
	case models.StatusDraft, models.StatusInReview, models.StatusRejected:
	default:
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(fmt.Sprintf("cannot cancel from %s", row.Status)))
	}
	now := nowUTC()
	updated, err := s.store.GetProcurementRepo().UpdateProcurementStatus(ctx, row.ID, models.StatusCancelled, nil, now)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	_ = s.approvalEngine().CancelCase(ctx, approvalrepo.SubjectProcurement, row.ID)
	detail := fmt.Sprintf("%s → %s", row.Status, models.StatusCancelled)
	if err := s.appendTimeline(ctx, row.ID, models.TimelineStatusChanged, "Status changed", &detail, principal.UserID, now); err != nil {
		return out, err
	}
	return s.enrichProcurement(ctx, updated)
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
	if row.Status != models.StatusInReview {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(fmt.Sprintf("cannot review from %s", row.Status)))
	}
	openOK := false
	if cur, err := s.approvalEngine().CurrentMandatory(ctx, approvalrepo.SubjectProcurement, id); err == nil && cur != nil && cur.OrgID != nil {
		openOK = s.canAuthorize(principal, "procurement.approve", cur.OrgID)
	}
	result, err := s.approvalEngine().RecordDecision(ctx, approvalrepo.SubjectProcurement, id, approval.DecisionInput{
		ActorUserID:      principal.UserID,
		Approve:          approve,
		Reason:           reason,
		OpenSlotEligible: openOK,
		PlatformOverride: principal.IsPlatformAdministrator,
	})
	if err != nil {
		return out, err
	}
	now := nowUTC()
	detail := "review recorded"
	if err := s.appendTimeline(ctx, row.ID, models.TimelineReviewRecorded, "Review recorded", &detail, principal.UserID, now); err != nil {
		return out, err
	}
	if result.GatesStatusFlip {
		to := models.StatusApproved
		var headReason *string
		if result.Rejected {
			to = models.StatusRejected
			headReason = reason
		}
		updated, err := s.store.GetProcurementRepo().UpdateProcurementStatus(ctx, row.ID, to, headReason, now)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		statusDetail := fmt.Sprintf("%s → %s", row.Status, to)
		if err := s.appendTimeline(ctx, row.ID, models.TimelineStatusChanged, "Status changed", &statusDetail, principal.UserID, now); err != nil {
			return out, err
		}
		return s.enrichProcurement(ctx, updated)
	}
	return s.enrichProcurement(ctx, row)
}
