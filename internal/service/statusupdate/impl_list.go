package statusupdate

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/statusupdate"
)

func (s *impl) List(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	query models.ListStatusUpdatesQuery,
) (models.ListStatusUpdatesResponse, error) {
	resp := models.ListStatusUpdatesResponse{Updates: []models.StatusUpdateDTO{}}
	repo := s.store.GetStatusUpdateRepo()

	if query.TargetType != "" && query.TargetID != nil {
		rows, err := repo.ListByTarget(ctx, query.TargetType, *query.TargetID)
		if err != nil {
			return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		filtered := make([]models.StatusUpdateDTO, 0, len(rows))
		for i := range rows {
			if err := s.authorize(principal, "status.read", &rows[i].OrgID); err != nil {
				continue
			}
			filtered = append(filtered, s.mapDTO(ctx, &rows[i]))
		}
		resp.Updates = filtered
		return resp, nil
	}

	if err := s.authorize(principal, "status.read", query.OrgID); err != nil {
		return resp, err
	}
	rows, err := repo.ListByOrgID(ctx, *query.OrgID)
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	resp.Updates = s.mapDTOList(ctx, rows)
	return resp, nil
}
