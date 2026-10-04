package transport

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/transport"
	"github.com/google/uuid"
)

func (s *impl) Allot(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	req *models.AllotTransportRequest,
) (models.TransportRequestDTO, error) {
	var out models.TransportRequestDTO
	if err := req.Validate(); err != nil {
		return out, invalidReq(err.Error())
	}
	legName := models.NormalizeLeg(req.Leg)
	cabType := models.NormalizeCabType(req.CabType)

	err := s.inTx(ctx, func(txs *impl) error {
		existing, err := txs.loadRequestForWrite(ctx, principal, id, "transport.allot")
		if err != nil {
			return err
		}

		pickup := cloneLeg(existing.Pickup)
		drop := cloneLeg(existing.Drop)
		leg := legRef(&pickup, &drop, legName)
		if leg.Status == nil {
			return invalidReq(legName + " leg is not scheduled")
		}
		switch *leg.Status {
		case models.LegStatusScheduled, models.LegStatusAllotted, models.LegStatusCancelled:
			// allot / re-allot
		default:
			return invalidReq("cannot allot fleet from status " + *leg.Status)
		}

		nextStatus := models.LegStatusAllotted
		leg.Status = &nextStatus
		leg.CabType = &cabType
		leg.FleetRegistration = ptr(req.RegistrationNumber)
		leg.FleetDriverName = ptr(req.DriverName)
		leg.FleetDriverContact = ptr(req.DriverContact)
		leg.FleetCarModel = ptr(req.CarModel)
		leg.CancellationReason = nil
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
