package transport

import (
	"context"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/transport"
)

func (s *impl) CreateChangeRequest(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.CreateChangeRequestBody,
) (models.TransportRequestDTO, error) {
	var out models.TransportRequestDTO
	if err := req.Validate(); err != nil {
		return out, invalidReq(err.Error())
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
		if leg.Status == nil || *leg.Status != models.LegStatusAllotted {
			return invalidReq("change requests are only allowed on an assigned (ALLOTTED) leg")
		}

		now := nowUTC()
		msg := strings.TrimSpace(req.Message)
		intent := req.Intent
		leg.ChangeIntent = &intent
		leg.ChangeMessage = &msg
		leg.ChangeRequestedAt = &now
		leg.ChangeProposedLocation = nil
		leg.ChangeProposedMapsURL = nil
		leg.ChangeProposedExpectedAt = nil
		if req.Intent == models.ChangeIntentReschedule && req.ProposedSchedule != nil {
			loc := models.NormalizeLocation(req.ProposedSchedule.Location)
			exp := req.ProposedSchedule.ExpectedAt.UTC()
			leg.ChangeProposedLocation = &loc
			leg.ChangeProposedMapsURL = req.ProposedSchedule.MapsURL
			leg.ChangeProposedExpectedAt = &exp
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

func (s *impl) DeleteChangeRequest(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	legName string,
) (models.TransportRequestDTO, error) {
	var out models.TransportRequestDTO
	legName = models.NormalizeLeg(legName)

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
		if leg.ChangeIntent == nil {
			return invalidReq("no open change request on this leg")
		}
		clearChangeRequest(leg)

		row, err := txs.saveLegs(ctx, existing, pickup, drop)
		if err != nil {
			return err
		}
		out, err = txs.enrichOne(ctx, row)
		return err
	})
	return out, err
}
