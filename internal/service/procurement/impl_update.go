package procurement

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/procurement"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
	"github.com/google/uuid"
)

func (s *impl) Update(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	req *models.UpdateProcurementRequest,
) (models.ProcurementDTO, error) {
	var out models.ProcurementDTO
	row, err := s.requireProcurement(ctx, id)
	if err != nil {
		return out, err
	}
	if row.RequestedByUserID != principal.UserID && !s.canAuthorize(principal, "procurement.write", &row.OrgID) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	if row.Status != models.StatusDraft {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("procurement cannot be edited in current status"))
	}
	title, desc := row.Title, row.Description
	amount := row.AmountCents
	venue, event := row.VenueID, row.EventID
	if req.Title != nil {
		title = *req.Title
	}
	if req.Description != nil {
		desc = *req.Description
	}
	if req.AmountCents != nil {
		amount = req.AmountCents
	}
	if req.VenueID != nil {
		venue = req.VenueID
	}
	if req.EventID != nil {
		event = req.EventID
	}
	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		updated, err := txs.store.GetProcurementRepo().UpdateProcurement(ctx, repo.UpdateProcurementParams{
			ID: id, Title: title, Description: desc, AmountCents: amount, VenueID: venue, EventID: event, UpdatedAt: now,
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if updated == nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage("procurement cannot be edited in current status"))
		}
		if err := txs.appendTimeline(ctx, id, models.TimelineEdited, "Procurement edited", nil, principal.UserID, now); err != nil {
			return err
		}
		out, err = txs.enrichProcurement(ctx, updated)
		return err
	})
	return out, err
}
