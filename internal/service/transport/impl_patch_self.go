package transport

import (
	"context"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/transport"
)

// PatchSelf lets a guest mutate their active trip without desk permission:
// add a missing leg (schedule), reschedule / cancel a SCHEDULED leg.
// Legs that already have a driver (ALLOTTED) or are DONE stay desk-only.
func (s *impl) PatchSelf(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.PatchTransportRequest,
) (models.TransportRequestDTO, error) {
	var out models.TransportRequestDTO
	if err := req.Validate(); err != nil {
		return out, invalidReq(err.Error())
	}
	if req.Schedule != nil {
		if err := req.Schedule.ValidateGuest(); err != nil {
			return out, invalidReq(err.Error())
		}
	}
	if req.DistanceKm != nil {
		return out, invalidReq("guests cannot set distance_km")
	}
	if req.Notes != nil {
		return out, invalidReq("guests cannot set notes")
	}
	if req.Status == nil && req.Schedule == nil {
		return out, invalidReq("provide schedule to add/reschedule a leg, or status CANCELLED to cancel")
	}
	legName := models.NormalizeLeg(req.Leg)

	err := s.inTx(ctx, func(txs *impl) error {
		existing, err := txs.store.GetTransportRepo().GetActiveByRequester(ctx, principal.UserID)
		if err != nil {
			return internalErr(err)
		}
		if existing == nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
				SetCustAppError(custerr.SetMessage("no active cab request"))
		}
		if existing.RequesterUserID == nil || *existing.RequesterUserID != principal.UserID {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
		}

		pickup := cloneLeg(existing.Pickup)
		drop := cloneLeg(existing.Drop)
		leg := legRef(&pickup, &drop, legName)

		from := deref(leg.Status)
		switch from {
		case models.LegStatusAllotted, models.LegStatusDone:
			return invalidReq("this leg already has a driver or is complete — ask the transport desk")
		}

		if req.Schedule != nil {
			if err := applySchedule(leg, req.Schedule, true); err != nil {
				return err
			}
		}

		if req.Status != nil {
			next := strings.ToUpper(strings.TrimSpace(*req.Status))
			if next != models.LegStatusCancelled {
				return invalidReq("guests may only set status to CANCELLED")
			}
			if from != models.LegStatusScheduled {
				return invalidReq("only an unassigned (SCHEDULED) leg can be cancelled by the guest")
			}
			if err := applyLegStatus(leg, next, req); err != nil {
				return err
			}
		}

		row, err := txs.saveLegs(ctx, existing, pickup, drop)
		if err != nil {
			return err
		}
		out, err = txs.enrichOne(ctx, row)
		return err
	})
	return out, err
}
