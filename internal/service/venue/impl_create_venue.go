package venue

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	venuerepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/venue"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/venue"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
)

func (s *impl) CreateVenue(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.CreateVenueRequest,
) (models.VenueDTO, error) {
	var out models.VenueDTO
	orgID := req.OrgID
	if err := s.authorize(principal, "venue.write", &orgID); err != nil {
		return out, err
	}

	org, err := s.store.GetVenueRepo().GetOrganizationByID(ctx, orgID)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if org == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if err := s.validateMetaForOrg(ctx, orgID, req.Meta); err != nil {
		return out, err
	}

	now := time.Now().UTC()
	hidden := false
	if req.IsHidden != nil {
		hidden = *req.IsHidden
	}
	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetVenueRepo().InsertVenue(ctx, venuerepo.CreateVenueParams{
			ID:          idutils.NewUUID(),
			OrgID:       orgID,
			Name:        req.Name,
			Description: req.Description,
			Meta:        req.Meta,
			IsHidden:    hidden,
			CreatedAt:   now,
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out = mapDTO(row)
		return nil
	})
	return out, err
}
