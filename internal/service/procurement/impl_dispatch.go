package procurement

import (
	"context"
	"fmt"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/procurement"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
	"github.com/google/uuid"
)

func (s *impl) Dispatch(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	req *models.DispatchRequest,
) (models.ProcurementDTO, error) {
	var out models.ProcurementDTO
	row, err := s.requireProcurement(ctx, id)
	if err != nil {
		return out, err
	}
	if err := s.requireApprover(principal, row); err != nil {
		return out, err
	}
	if row.Status != models.StatusApproved {
		return out, invalidErr(fmt.Sprintf("cannot dispatch from %s", row.Status))
	}
	amount, ok := positiveAmount(row.AmountCents)
	if !ok {
		return out, invalidErr("procurement amount is required")
	}
	stored := int64(0)
	if row.DispatchedCents != nil {
		stored = *row.DispatchedCents
	}
	applied := ApplyDispatchAmount(stored, amount, req.AmountCents)
	if applied.Already {
		return out, conflictErr("already dispatched")
	}
	if applied.Exceeds {
		return out, conflictErr(fmt.Sprintf("dispatch amount exceeds remaining amount: amount_cents=%d remaining_cents=%d", req.AmountCents, applied.Remaining))
	}

	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		updated, err := txs.store.GetProcurementRepo().SetProcurementDispatch(ctx, id, applied.NewTotal, now, now)
		if err != nil {
			return internalErr(err)
		}
		if updated == nil {
			return invalidErr("status changed concurrently")
		}
		name, email := txs.lookupUserDisplay(ctx, principal.UserID)
		who := actorPhrase(name, email)
		detail := fmt.Sprintf("amount_cents=%d", req.AmountCents)
		message := fmt.Sprintf("%s marked %s dispatched", who, formatRupees(req.AmountCents))
		if stored > 0 && applied.NewTotal == amount {
			message = fmt.Sprintf("%s marked the remaining %s dispatched", who, formatRupees(req.AmountCents))
		}
		if err := txs.appendTimeline(ctx, id, models.TimelineDispatched, message, &detail, principal.UserID, now); err != nil {
			return err
		}
		out, err = txs.enrichProcurement(ctx, updated)
		return err
	})
	return out, err
}

func (s *impl) Undispatch(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	req *models.DispatchRequest,
) (models.ProcurementDTO, error) {
	var out models.ProcurementDTO
	row, err := s.requireProcurement(ctx, id)
	if err != nil {
		return out, err
	}
	if err := s.requireApprover(principal, row); err != nil {
		return out, err
	}
	if row.Status != models.StatusApproved {
		return out, invalidErr(fmt.Sprintf("cannot clear dispatch from %s", row.Status))
	}
	stored := int64(0)
	if row.DispatchedCents != nil {
		stored = *row.DispatchedCents
	}
	applied := ApplyClearAmount(stored, req.AmountCents)
	if applied.Nothing {
		return out, conflictErr("nothing is dispatched")
	}
	if applied.Exceeds {
		return out, conflictErr(fmt.Sprintf("clear amount exceeds dispatched amount: amount_cents=%d dispatched_cents=%d", req.AmountCents, stored))
	}

	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		var updated *repo.Procurement
		if applied.NewTotal == 0 {
			updated, err = txs.store.GetProcurementRepo().ClearProcurementDispatch(ctx, id, now)
		} else {
			updated, err = txs.store.GetProcurementRepo().SetProcurementDispatch(ctx, id, applied.NewTotal, now, now)
		}
		if err != nil {
			return internalErr(err)
		}
		if updated == nil {
			return invalidErr("status changed concurrently")
		}
		name, email := txs.lookupUserDisplay(ctx, principal.UserID)
		who := actorPhrase(name, email)
		detail := fmt.Sprintf("amount_cents=%d", req.AmountCents)
		message := fmt.Sprintf("%s cleared %s of the dispatch. %s stays dispatched", who, formatRupees(req.AmountCents), formatRupees(applied.NewTotal))
		if applied.NewTotal == 0 {
			message = fmt.Sprintf("%s cleared the dispatch of %s", who, formatRupees(req.AmountCents))
		}
		if err := txs.appendTimeline(ctx, id, models.TimelineUndispatched, message, &detail, principal.UserID, now); err != nil {
			return err
		}
		out, err = txs.enrichProcurement(ctx, updated)
		return err
	})
	return out, err
}

func (s *impl) requireApprover(principal authmodels.AuthenticatedPrincipal, row *repo.Procurement) error {
	if principal.IsPlatformAdministrator || principal.IsGeneralAdmin {
		return nil
	}
	if s.canAuthorize(principal, "procurement.approve", &row.OrgID) || s.canAuthorize(principal, "procurement.approve", &row.VerticalOrgID) {
		return nil
	}
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
}

func (s *impl) clearStoredDispatch(
	ctx context.Context,
	row *repo.Procurement,
	actor uuid.UUID,
	now time.Time,
	reason string,
) (*repo.Procurement, error) {
	if !hasStoredDispatch(row) {
		return row, nil
	}
	cleared, err := s.store.GetProcurementRepo().ClearProcurementDispatch(ctx, row.ID, now)
	if err != nil {
		return nil, internalErr(err)
	}
	if cleared == nil {
		return nil, invalidErr("status changed concurrently")
	}
	name, email := s.lookupUserDisplay(ctx, actor)
	message := fmt.Sprintf("%s cleared the dispatch of %s", actorPhrase(name, email), formatRupees(*row.DispatchedCents))
	if reason != "" {
		message += " " + reason
	}
	detail := fmt.Sprintf("amount_cents=%d", *row.DispatchedCents)
	if err := s.appendTimeline(ctx, row.ID, models.TimelineUndispatched, message, &detail, actor, now); err != nil {
		return nil, err
	}
	return cleared, nil
}
