package venue

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/venue"
	"github.com/google/uuid"
)

func (s *impl) GetVenue(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
) (models.VenueDTO, error) {
	var out models.VenueDTO
	row, err := s.store.GetVenueRepo().GetVenueByID(ctx, id)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if row == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	orgID := row.OrgID
	if err := s.authorize(principal, "venue.read", &orgID); err != nil {
		return out, err
	}
	return mapDTO(row), nil
}
