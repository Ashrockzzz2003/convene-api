package transport

import (
	"context"
	"strings"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/transport"
	"github.com/google/uuid"
)

func (s *impl) Patch(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	req *models.PatchTransportRequest,
) (models.TransportRequestDTO, error) {
	var out models.TransportRequestDTO
	if err := req.Validate(); err != nil {
		return out, invalidReq(err.Error())
	}
	legName := models.NormalizeLeg(req.Leg)

	err := s.inTx(ctx, func(txs *impl) error {
		existing, err := txs.loadRequestForWrite(ctx, principal, id, "transport.allot")
		if err != nil {
			return err
		}

		pickup := cloneLeg(existing.Pickup)
		drop := cloneLeg(existing.Drop)
		leg := legRef(&pickup, &drop, legName)

		if req.Schedule != nil {
			if err := applySchedule(leg, req.Schedule, false); err != nil {
				return err
			}
			clearChangeRequest(leg)
		}

		switch {
		case req.Status != nil:
			next := strings.ToUpper(strings.TrimSpace(*req.Status))
			if err := applyLegStatus(leg, next, req); err != nil {
				return err
			}
			clearChangeRequest(leg)
		case req.DistanceKm != nil:
			if leg.Status == nil || *leg.Status == models.LegStatusDone {
				return invalidReq("cannot set distance_km on this leg")
			}
			leg.DistanceKm = req.DistanceKm
		case req.CancellationReason != nil:
			leg.CancellationReason = req.CancellationReason
		}

		if req.HasNotes() {
			existing.Notes = models.MergeTransportNotes(existing.Notes, *req.Notes)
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
