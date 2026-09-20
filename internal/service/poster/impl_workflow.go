package poster

import (
	"context"
	"fmt"

	"github.com/IAmRiteshKoushik/convene-platform/internal/approval"
	approvalrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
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
	head, err := s.requireHead(ctx, lineageID)
	if err != nil {
		return models.PosterDTO{}, err
	}
	if err := s.ensurePosterCase(ctx, head.OrgID, lineageID, head.RequestedByUserID); err != nil {
		return models.PosterDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	return s.transitionStatus(ctx, principal, lineageID, "poster.write", models.StatusInReview, nil, map[string]bool{
		models.StatusDraft:    true,
		models.StatusRejected: true,
	})
}

func (s *impl) Cancel(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
) (models.PosterDTO, error) {
	dto, err := s.transitionStatus(ctx, principal, lineageID, "poster.write", models.StatusCancelled, nil, map[string]bool{
		models.StatusDraft:    true,
		models.StatusInReview: true,
		models.StatusRejected: true,
	})
	if err != nil {
		return dto, err
	}
	_ = s.approvalEngine().CancelCase(ctx, approvalrepo.SubjectPoster, lineageID)
	return dto, nil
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
	head, err := s.requireHead(ctx, lineageID)
	if err != nil {
		return out, err
	}
	if head.Status != models.StatusInReview {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(fmt.Sprintf("cannot review from status %s", head.Status)))
	}
	if err := s.ensurePosterCase(ctx, head.OrgID, lineageID, head.RequestedByUserID); err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}

	result, err := s.approvalEngine().RecordDecision(ctx, approvalrepo.SubjectPoster, lineageID, approval.DecisionInput{
		ActorUserID:      principal.UserID,
		Approve:          approve,
		Reason:           reason,
		OpenSlotEligible: s.canAuthorize(principal, "poster.review", &head.OrgID),
		PlatformOverride: principal.IsPlatformAdministrator,
	})
	if err != nil {
		return out, err
	}

	now := nowUTC()
	detail := "OPTIONAL"
	if result.GatesStatusFlip {
		detail = "MANDATORY"
	}
	if approve {
		detail += " APPROVED"
	} else {
		detail += " REJECTED"
	}
	if err := s.appendTimeline(ctx, head.ID, models.TimelineReviewRecorded, "Review recorded", &detail, principal.UserID, now); err != nil {
		return out, err
	}

	if result.GatesStatusFlip {
		toStatus := models.StatusApproved
		var headReason *string
		if result.Rejected {
			toStatus = models.StatusRejected
			headReason = reason
		}
		row, err := s.store.GetPosterRepo().UpdateHeadStatus(ctx, head.ID, toStatus, headReason, now)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		statusDetail := fmt.Sprintf("%s → %s", head.Status, toStatus)
		if err := s.appendTimeline(ctx, row.ID, models.TimelineStatusChanged, "Status changed", &statusDetail, principal.UserID, now); err != nil {
			return out, err
		}
		return s.enrichDetail(ctx, row)
	}

	return s.enrichDetail(ctx, head)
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
	row, err := s.store.GetPosterRepo().UpdateHeadStatus(ctx, head.ID, toStatus, rejectionReason, now)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	detail := fmt.Sprintf("%s → %s", head.Status, toStatus)
	if err := s.appendTimeline(ctx, row.ID, models.TimelineStatusChanged, "Status changed", &detail, principal.UserID, now); err != nil {
		return out, err
	}
	return s.enrichDetail(ctx, row)
}
