package poster

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/poster"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/poster"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

func (s *impl) Update(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
	req *models.UpdatePosterRequest,
) (models.PosterDTO, error) {
	var out models.PosterDTO
	head, err := s.requireHead(ctx, lineageID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "poster.write", &head.OrgID); err != nil {
		return out, err
	}
	if !canEditStatus(head.Status) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("poster cannot be edited in current status"))
	}

	title := head.Title
	if req.Title != nil {
		title = *req.Title
	}
	details := head.Details
	if req.Details != nil {
		details = *req.Details
	}
	posterType := head.PosterType
	if req.PosterType != nil {
		posterType = *req.PosterType
	}
	designer := head.AssignedDesigner
	if req.AssignedDesigner != nil {
		designer = req.AssignedDesigner
	}
	dueAt := head.DueAt
	if req.DueAt != nil {
		dueAt = req.DueAt
	}

	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetPosterRepo().InsertPoster(ctx, repo.InsertPosterParams{
			ID:                idutils.NewUUID(),
			LineageID:         head.LineageID,
			Version:           head.Version + 1,
			OrgID:             head.OrgID,
			VenueID:           head.VenueID,
			EventID:           head.EventID,
			Title:             title,
			Details:           details,
			PosterType:        posterType,
			Status:            head.Status,
			VenueName:         head.VenueName,
			EventName:         head.EventName,
			RequestedByUserID: head.RequestedByUserID,
			AssignedDesigner:  designer,
			RejectionReason:   head.RejectionReason,
			DueAt:             dueAt,
			CreatedAt:         now,
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if err := txs.copyAttachmentsFrom(ctx, head.ID, row.ID, principal.UserID, now); err != nil {
			return err
		}
		if err := txs.appendTimeline(ctx, row.ID, models.TimelineEdited, "Poster metadata updated", nil, principal.UserID, now); err != nil {
			return err
		}
		out, err = txs.enrichDetail(ctx, row)
		return err
	})
	return out, err
}
