package procurement

import (
	"context"
	"fmt"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	approvalrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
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
	if row.Status == models.StatusCancelled {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("cancelled procurement cannot be edited"))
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

	fromStatus := row.Status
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
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}

		// Any edit invalidates in-flight / prior approval; withdraw the case and
		// return the spend to DRAFT so the requester must submit again.
		if fromStatus != models.StatusDraft {
			if err := txs.approvalEngine().WithdrawCaseForEdit(ctx, approvalrepo.SubjectProcurement, id); err != nil {
				return err
			}
			flipped, err := txs.store.GetProcurementRepo().UpdateProcurementStatus(ctx, id, models.StatusDraft, fromStatus, nil, now)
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
			if err := txs.appendTimeline(ctx, id, models.TimelineStatusChanged, "Status changed", &detail, principal.UserID, now); err != nil {
				return err
			}
		} else if err := txs.approvalEngine().WithdrawCaseForEdit(ctx, approvalrepo.SubjectProcurement, id); err != nil {
			// DRAFT may still have an OPEN case after a prior withdraw; clear chips.
			return err
		}

		if err := txs.appendTimeline(ctx, id, models.TimelineEdited, "Procurement edited", nil, principal.UserID, now); err != nil {
			return err
		}
		out, err = txs.enrichProcurement(ctx, updated)
		return err
	})
	return out, err
}
