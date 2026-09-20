package venue

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/venue"
)

func (s *impl) ListVenues(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	query models.ListVenuesQuery,
) (models.ListVenuesResponse, error) {
	resp := models.ListVenuesResponse{Venues: []models.VenueDTO{}}

	if query.OrgID != nil {
		if err := s.authorize(principal, "venue.read", query.OrgID); err != nil {
			return resp, err
		}
		rows, err := s.store.GetVenueRepo().ListVenuesByOrgID(ctx, *query.OrgID, query.IncludeHidden)
		if err != nil {
			return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		for i := range rows {
			resp.Venues = append(resp.Venues, mapDTO(&rows[i]))
		}
		return resp, nil
	}

	// Unscoped list: general/super only (Authorize with nil org).
	if err := s.authorize(principal, "venue.read", nil); err != nil {
		return resp, err
	}

	rows, err := s.store.GetVenueRepo().ListAllVenues(ctx, query.IncludeHidden)
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	for i := range rows {
		resp.Venues = append(resp.Venues, mapDTO(&rows[i]))
	}
	return resp, nil
}
