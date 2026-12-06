package venue

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	venuerepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/venue"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/venue"
	"github.com/google/uuid"
)

func (s *impl) UpdateVenue(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	req *models.UpdateVenueRequest,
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

	name := existing.Name
	if req.Name != nil {
		name = *req.Name
	}
	desc := existing.Description
	if req.Description != nil {
		desc = req.Description
	}
	meta := existing.Meta
	if req.Meta != nil {
		meta = *req.Meta
	}
	hidden := existing.IsHidden
	if req.IsHidden != nil {
		hidden = *req.IsHidden
	}

	if err := s.validateMetaForOrg(ctx, orgID, meta); err != nil {
		return out, err
	}

	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetVenueRepo().UpdateVenue(ctx, venuerepo.UpdateVenueParams{
			ID:          id,
			Name:        name,
			Description: desc,
			Meta:        meta,
			IsHidden:    hidden,
			UpdatedAt:   time.Now().UTC(),
		})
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
