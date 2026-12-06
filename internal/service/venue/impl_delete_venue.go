package venue

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/venue"
	"github.com/google/uuid"
)

func (s *impl) DeleteVenue(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
) (models.VenueDTO, error) {
	var out models.VenueDTO
	existing, err := s.store.GetVenueRepo().GetVenueByID(ctx, id)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if existing == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	orgID := existing.OrgID
	if err := s.authorize(principal, "venue.write", &orgID); err != nil {
		return out, err
	}
	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetVenueRepo().SoftHideVenue(ctx, id, time.Now().UTC())
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if row == nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		out = mapDTO(row)
		return nil
	})
	return out, err
}
