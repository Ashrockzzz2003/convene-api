package poster

import (
	"context"
	"fmt"

	"github.com/IAmRiteshKoushik/convene-platform/internal/approval"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	approvalrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/poster"
	"github.com/google/uuid"
)

func (s *impl) approvalEngine() *approval.Engine {
	return approval.NewEngine(s.store.GetApprovalRepo(), approval.Global())
}

func (s *impl) ensurePosterCase(ctx context.Context, headOrgID, lineageID, proposer uuid.UUID) error {
	_, _, err := s.approvalEngine().OpenCase(ctx, approval.OpenCaseInput{
		PolicyKey:      approval.PolicyPosterDefault,
		SubjectType:    approvalrepo.SubjectPoster,
		SubjectID:      lineageID,
		ProposerUserID: proposer,
		Fields:         approval.SubjectFields{OrgID: headOrgID},
	})
	return err
}

func (s *impl) Submit(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
) (models.PosterDTO, error) {
	var out models.PosterDTO
	err := s.inTx(ctx, func(txs *impl) error {
		head, err := txs.requireHead(ctx, lineageID)
		if err != nil {
			return err
		}
		if head.Status == models.StatusRejected {
			if err := txs.approvalEngine().ReopenCase(ctx, approvalrepo.SubjectPoster, lineageID); err != nil {
				return err
			}
		}
		if err := txs.ensurePosterCase(ctx, head.OrgID, lineageID, head.RequestedByUserID); err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out, err = txs.doTransitionStatus(ctx, principal, lineageID, "poster.write", models.StatusInReview, nil, map[string]bool{
			models.StatusDraft:    true,
			models.StatusRejected: true,
		})
		return err
	})
	return out, err
}

func (s *impl) Cancel(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
) (models.PosterDTO, error) {
	var out models.PosterDTO
	err := s.inTx(ctx, func(txs *impl) error {
		dto, err := txs.doTransitionStatus(ctx, principal, lineageID, "poster.write", models.StatusCancelled, nil, map[string]bool{
			models.StatusDraft:    true,
			models.StatusInReview: true,
			models.StatusRejected: true,
			models.StatusApproved: true,
		})
		if err != nil {
			return err
		}
		if err := txs.approvalEngine().CancelCase(ctx, approvalrepo.SubjectPoster, lineageID); err != nil {
			return err
		}
		out = dto
		return nil
	})
	return out, err
}

func (s *impl) Approve(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
) (models.PosterDTO, error) {
	return s.recordReview(ctx, principal, lineageID, true, nil)
}

func (s *impl) Reject(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
	req *models.RejectPosterRequest,
) (models.PosterDTO, error) {
	reason := req.Reason
	return s.recordReview(ctx, principal, lineageID, false, &reason)
}

func (s *impl) recordReview(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
	approve bool,
	reason *string,
) (models.PosterDTO, error) {
	var out models.PosterDTO
	err := s.inTx(ctx, func(txs *impl) error {
		head, err := txs.requireHead(ctx, lineageID)
		if err != nil {
			return err
		}
		if approve && head.Status != models.StatusInReview {
			return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage(fmt.Sprintf("cannot review from status %s", head.Status)))
		}
		if !approve && head.Status != models.StatusInReview && head.Status != models.StatusApproved {
			return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage(fmt.Sprintf("cannot review from status %s", head.Status)))
		}
		if head.Status == models.StatusApproved {
			if err := txs.approvalEngine().ReopenCase(ctx, approvalrepo.SubjectPoster, lineageID); err != nil {
				return err
			}
		}
		if err := txs.ensurePosterCase(ctx, head.OrgID, lineageID, head.RequestedByUserID); err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}

		global := principal.IsPlatformAdministrator || principal.IsGeneralAdmin
		overrideBy := ""
		if principal.IsPlatformAdministrator {
			overrideBy = "platform administrator"
		} else if principal.IsGeneralAdmin {
			overrideBy = "general administrator"
		}
		result, err := txs.approvalEngine().RecordDecision(ctx, approvalrepo.SubjectPoster, lineageID, approval.DecisionInput{
			ActorUserID:      principal.UserID,
			Approve:          approve,
			Reason:           reason,
			OpenSlotEligible: txs.canAuthorize(principal, "poster.review", &head.OrgID) || principal.IsGeneralAdmin,
			PlatformOverride: global,
			OverrideBy:       overrideBy,
		})
		if err != nil {
			return err
		}

		now := nowUTC()
		detail := "OPTIONAL"
		if result.GatesStatusFlip {
			detail = "MANDATORY"
		}
		if approve {
			detail += " APPROVED"
			if global {
				detail += " GLOBAL"
			}
		} else {
			detail += " REJECTED"
		}
		if err := txs.appendTimeline(ctx, head.ID, models.TimelineReviewRecorded, "Review recorded", &detail, principal.UserID, now); err != nil {
			return err
		}

		if result.GatesStatusFlip {
			toStatus := models.StatusApproved
			var headReason *string
			if result.Rejected {
				toStatus = models.StatusRejected
				headReason = reason
			}
			row, err := txs.store.GetPosterRepo().UpdateHeadStatus(ctx, head.ID, toStatus, head.Status, headReason, now)
			if err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
			if row == nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
					SetCustAppError(custerr.SetMessage("status changed concurrently"))
			}
			statusDetail := fmt.Sprintf("%s → %s", head.Status, toStatus)
			if err := txs.appendTimeline(ctx, row.ID, models.TimelineStatusChanged, "Status changed", &statusDetail, principal.UserID, now); err != nil {
				return err
			}
			out, err = txs.enrichDetail(ctx, row)
			return err
		}

		out, err = txs.enrichDetail(ctx, head)
		return err
	})
	return out, err
}

func (s *impl) transitionStatus(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
	permission string,
	toStatus string,
	rejectionReason *string,
	from map[string]bool,
) (models.PosterDTO, error) {
	var out models.PosterDTO
	err := s.inTx(ctx, func(txs *impl) error {
		var err error
		out, err = txs.doTransitionStatus(ctx, principal, lineageID, permission, toStatus, rejectionReason, from)
		return err
	})
	return out, err
}

func (s *impl) doTransitionStatus(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
	permission string,
	toStatus string,
	rejectionReason *string,
	from map[string]bool,
) (models.PosterDTO, error) {
	var out models.PosterDTO
	head, err := s.requireHead(ctx, lineageID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, permission, &head.OrgID); err != nil {
		return out, err
	}
	if !from[head.Status] {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(fmt.Sprintf("cannot transition from %s to %s", head.Status, toStatus)))
	}

	now := nowUTC()
	row, err := s.store.GetPosterRepo().UpdateHeadStatus(ctx, head.ID, toStatus, head.Status, rejectionReason, now)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if row == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("status changed concurrently"))
	}
	detail := fmt.Sprintf("%s → %s", head.Status, toStatus)
	if err := s.appendTimeline(ctx, row.ID, models.TimelineStatusChanged, "Status changed", &detail, principal.UserID, now); err != nil {
		return out, err
	}
	return s.enrichDetail(ctx, row)
}
