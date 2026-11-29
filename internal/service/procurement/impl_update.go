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
		return out, invalidErr("cancelled procurement cannot be edited")
	}

	title, desc := row.Title, row.Description
	amount := row.AmountCents
	venue, event := row.VenueID, row.EventID
	vertical := row.VerticalOrgID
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
	verticalChanged := req.VerticalOrgID != nil && *req.VerticalOrgID != row.VerticalOrgID
	if verticalChanged {
		if !mayChangeChargedDesk(principal) {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN).
				SetCustAppError(custerr.SetMessage("only a general or platform admin can change the charged desk"))
		}
		if _, err := s.store.GetProcurementRepo().GetOrganizationByID(ctx, *req.VerticalOrgID); err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
				SetCustAppError(custerr.SetMessage("vertical org not found"))
		}
		vertical = *req.VerticalOrgID
	}

	heads, err := s.store.GetProcurementRepo().ListBillHeadsByProcurementID(ctx, id)
	if err != nil {
		return out, internalErr(err)
	}
	receipt, headCount := receiptFromHeads(heads)
	snap := snapshotFromRow(row, receipt, headCount)
	decision := DecideEdit(snap, req.AmountCents, req.AmountCents != nil)
	if decision.FlagBelowFloor {
		return out, conflictErr(belowDispatchMessage(req.AmountCents, decision.FloorCents))
	}
	if decision.KeepApproved && req.AmountCents != nil && !sameCents(row.AmountCents, req.AmountCents) {
		if err := s.rejectRaiseOverIncome(ctx, snap, req.AmountCents); err != nil {
			return out, err
		}
	}

	fromStatus := row.Status
	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		updated, err := txs.store.GetProcurementRepo().UpdateProcurement(ctx, repo.UpdateProcurementParams{
			ID: id, Title: title, Description: desc, AmountCents: amount, VenueID: venue, EventID: event,
			VerticalOrgID: vertical, UpdatedAt: now,
		})
		if err != nil {
			return internalErr(err)
		}
		if updated == nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}

		if decision.KeepApproved {
			if decision.PersistFloor {
				stored, err := txs.store.GetProcurementRepo().SetProcurementDispatch(ctx, id, decision.FloorCents, now, now)
				if err != nil {
					return internalErr(err)
				}
				if stored == nil {
					return invalidErr("status changed concurrently")
				}
				updated = stored
			}
			name, email := txs.lookupUserDisplay(ctx, principal.UserID)
			message, detail := keptDispatchEditMessage(name, email, row, req, decision.FloorCents)
			if err := txs.appendTimeline(ctx, id, models.TimelineEdited, message, detail, principal.UserID, now); err != nil {
				return err
			}
			out, err = txs.enrichProcurement(ctx, updated)
			return err
		}

		// Any edit invalidates in-flight / prior approval; withdraw the case and
		// return the spend to DRAFT so the requester must submit again.
		if fromStatus != models.StatusDraft {
			if err := txs.clearProcurementCase(ctx, id, verticalChanged); err != nil {
				return err
			}
			flipped, err := txs.store.GetProcurementRepo().UpdateProcurementStatus(ctx, id, models.StatusDraft, fromStatus, nil, now)
			if err != nil {
				return internalErr(err)
			}
			if flipped == nil {
				return invalidErr("status changed concurrently")
			}
			updated = flipped
			detail := fmt.Sprintf("%s → %s", fromStatus, models.StatusDraft)
			if err := txs.appendTimeline(ctx, id, models.TimelineStatusChanged, "Status changed", &detail, principal.UserID, now); err != nil {
				return err
			}
		} else if err := txs.clearProcurementCase(ctx, id, verticalChanged); err != nil {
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

func (s *impl) rejectRaiseOverIncome(ctx context.Context, snap SpendSnapshot, next *int64) error {
	if next == nil || snap.AmountCents == nil || *next <= *snap.AmountCents {
		return nil
	}
	income, pendingPaise, dispatchedPaise, err := s.registrationPool(ctx)
	if err != nil {
		return err
	}
	class := Classify(snap)
	previous := class.PoolPendingCents + class.PoolDispatchedCents
	if CommitExceedsIncomeReplacing(*next, previous, pendingPaise, dispatchedPaise, income) {
		return conflictErr(incomeCapMessage())
	}
	return nil
}

func keptDispatchEditMessage(name, email string, row *repo.Procurement, req *models.UpdateProcurementRequest, floor int64) (string, *string) {
	who := actorPhrase(name, email)
	if req.AmountCents != nil && !sameCents(row.AmountCents, req.AmountCents) && row.AmountCents != nil {
		message := fmt.Sprintf("%s changed the amount from %s to %s. %s stays dispatched",
			who, formatRupees(*row.AmountCents), formatRupees(*req.AmountCents), formatRupees(floor))
		detail := fmt.Sprintf("amount_cents %d → %d", *row.AmountCents, *req.AmountCents)
		return message, &detail
	}
	fields := editedFieldNames(row, req)
	message := fmt.Sprintf("%s edited %s", who, fields)
	return message, nil
}

func editedFieldNames(row *repo.Procurement, req *models.UpdateProcurementRequest) string {
	names := make([]string, 0, 4)
	if req.Title != nil && *req.Title != row.Title {
		names = append(names, "title")
	}
	if req.Description != nil && *req.Description != row.Description {
		names = append(names, "description")
	}
	if req.VenueID != nil && !sameUUID(req.VenueID, row.VenueID) {
		names = append(names, "venue")
	}
	if req.EventID != nil && !sameUUID(req.EventID, row.EventID) {
		names = append(names, "event")
	}
	if req.VerticalOrgID != nil && *req.VerticalOrgID != row.VerticalOrgID {
		names = append(names, "desk")
	}
	if len(names) == 0 {
		return "the spend"
	}
	out := names[0]
	for i := 1; i < len(names); i++ {
		out += ", " + names[i]
	}
	return out
}

func mayChangeChargedDesk(principal authmodels.AuthenticatedPrincipal) bool {
	return principal.IsPlatformAdministrator || principal.IsGeneralAdmin
}

func (s *impl) clearProcurementCase(ctx context.Context, id uuid.UUID, drop bool) error {
	if drop {
		return s.approvalEngine().DropCase(ctx, approvalrepo.SubjectProcurement, id)
	}
	return s.approvalEngine().WithdrawCaseForEdit(ctx, approvalrepo.SubjectProcurement, id)
}

func sameUUID(a, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
