package poster

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/poster"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/poster"
)

func (s *impl) List(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	query models.ListPostersQuery,
) (models.ListPostersResponse, error) {
	var out models.ListPostersResponse
	prOrgID, err := s.prOrgID(ctx)
	if err != nil {
		return out, err
	}

	var rows []repo.Poster
	switch {
	case query.VenueID != nil:
		venue, err := s.store.GetVenueRepo().GetVenueByID(ctx, *query.VenueID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if venue == nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		if !s.canAuthorize(principal, "poster.read", &prOrgID) &&
			!s.canAuthorize(principal, "venue.read", &venue.OrgID) {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
		}
		rows, err = s.store.GetPosterRepo().ListHeadsByVenueID(ctx, *query.VenueID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
	case query.EventID != nil:
		ev, err := s.store.GetEventRepo().GetEventByID(ctx, *query.EventID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if ev == nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		if !s.canAuthorize(principal, "poster.read", &prOrgID) &&
			!s.canAuthorize(principal, "event.read", &ev.OrgID) {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
		}
		rows, err = s.store.GetPosterRepo().ListHeadsByEventID(ctx, *query.EventID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
	default:
		if err := s.authorize(principal, "poster.read", &prOrgID); err != nil {
			return out, err
		}
		rows, err = s.store.GetPosterRepo().ListHeadsByOrg(ctx, prOrgID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
	}

	rows = filterHeads(rows, query)
	sortHeadsByUpdatedAt(rows)
	out.Posters = make([]models.PosterDTO, 0, len(rows))
	for i := range rows {
		dto, err := s.enrichListItem(ctx, &rows[i])
		if err != nil {
			return out, err
		}
		out.Posters = append(out.Posters, dto)
	}
	return out, nil
}
