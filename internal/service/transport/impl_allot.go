package transport

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/transport"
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
	switch existing.Status {
	case models.StatusNew, models.StatusCancelled, models.StatusAllotted:
		// allot / re-allot allowed
	default:
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("cannot allot fleet from status " + existing.Status))
	}

	row, err := s.store.GetTransportRepo().UpdateRequest(ctx, repo.UpdateRequestParams{
		ID:                 id,
		Status:             models.StatusAllotted,
		FleetRegistration:  ptr(req.RegistrationNumber),
		FleetDriverName:    ptr(req.DriverName),
		FleetDriverContact: ptr(req.DriverContact),
		FleetCarModel:      ptr(req.CarModel),
		CancellationReason: nil,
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
