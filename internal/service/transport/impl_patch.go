package transport

import (
	"context"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/transport"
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
	existing, err := s.store.GetTransportRepo().GetRequestByID(ctx, id)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if existing == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if err := s.authorize(principal, "transport.allot", &existing.OrgID); err != nil {
		return out, err
	}

	next := existing.Status
	if req.Status != nil {
		next = strings.ToUpper(strings.TrimSpace(*req.Status))
	}
	if err := validateTransition(existing.Status, next); err != nil {
		return out, err
	}

	reason := existing.CancellationReason
	if req.CancellationReason != nil {
		reason = req.CancellationReason
	}
	if next == models.StatusCancelled && (reason == nil || strings.TrimSpace(*reason) == "") {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("cancellation_reason is required when cancelling"))
	}
	if next == models.StatusNew || next == models.StatusAllotted {
		if existing.Status == models.StatusCancelled {
			reason = nil
		}
	}

	fleetReg := existing.FleetRegistration
	fleetName := existing.FleetDriverName
	fleetContact := existing.FleetDriverContact
	fleetModel := existing.FleetCarModel
	if next == models.StatusNew {
		fleetReg, fleetName, fleetContact, fleetModel = nil, nil, nil, nil
	}

	row, err := s.store.GetTransportRepo().UpdateRequest(ctx, repo.UpdateRequestParams{
		ID:                 id,
		Status:             next,
		FleetRegistration:  fleetReg,
		FleetDriverName:    fleetName,
		FleetDriverContact: fleetContact,
		FleetCarModel:      fleetModel,
		CancellationReason: reason,
		UpdatedAt:          nowUTC(),
	})
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if row == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	return s.enrich(ctx, row)
}

func validateTransition(from, to string) error {
	if from == to {
		return nil
	}
	ok := false
	switch from {
	case models.StatusNew:
		ok = to == models.StatusAllotted || to == models.StatusCancelled
	case models.StatusAllotted:
		ok = to == models.StatusDone || to == models.StatusCancelled || to == models.StatusNew
	case models.StatusCancelled:
		ok = to == models.StatusNew || to == models.StatusAllotted
	case models.StatusDone:
		ok = false
	}
	if !ok {
		return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("invalid status transition from " + from + " to " + to))
	}
	return nil
}
