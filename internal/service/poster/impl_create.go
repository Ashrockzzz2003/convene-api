package poster

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/poster"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/poster"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
)

func (s *impl) Create(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.CreatePosterRequest,
) (models.PosterDTO, error) {
	var out models.PosterDTO
	prOrgID, err := s.prOrgID(ctx)
	if err != nil {
		return out, err
	}

	venueID, eventID, venueName, eventName, venueOrgID, eventOrgID, err := s.resolveVenueEvent(ctx, req.VenueID, req.EventID)
	if err != nil {
		return out, err
	}
	if err := s.authorizeCreate(ctx, principal, prOrgID, venueID, eventID, venueOrgID, eventOrgID); err != nil {
		return out, err
	}

	now := nowUTC()
	lineageID := idutils.NewUUID()
	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetPosterRepo().InsertPoster(ctx, repo.InsertPosterParams{
			ID:                lineageID,
			LineageID:         lineageID,
			Version:           1,
			OrgID:             prOrgID,
			VenueID:           venueID,
			EventID:           eventID,
			Title:             req.Title,
			Details:           req.Details,
			PosterType:        req.PosterType,
			AudienceType:      req.AudienceType,
			Status:            models.StatusDraft,
			VenueName:         venueName,
			EventName:         eventName,
			RequestedByUserID: principal.UserID,
			AssignedDesigner:  req.AssignedDesigner,
			DueAt:             req.DueAt,
			CreatedAt:         now,
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if err := txs.appendTimeline(ctx, row.ID, models.TimelineCreated, "Poster created", nil, principal.UserID, now); err != nil {
			return err
		}
		out, err = txs.enrichDetail(ctx, row)
		return err
	})
	return out, err
}
