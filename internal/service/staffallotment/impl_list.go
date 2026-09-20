package staffallotment

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/staffallotment"
	"github.com/google/uuid"
)

func (s *impl) List(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	query models.ListStaffAllotmentsQuery,
) (models.ListStaffAllotmentsResponse, error) {
	resp := models.ListStaffAllotmentsResponse{Allotments: []models.StaffAllotmentDTO{}}
	repo := s.store.GetStaffAllotmentRepo()

	if query.Mine {
		members, err := repo.ListOrgMembersByUser(ctx, principal.UserID)
		if err != nil {
			return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		ids := make([]uuid.UUID, 0, len(members))
		for _, m := range members {
			if query.OrgID != nil && m.OrgID != *query.OrgID {
				continue
			}
			if err := s.authorize(principal, "staff.read", &m.OrgID); err != nil {
				continue
			}
			ids = append(ids, m.ID)
		}
		rows, err := repo.ListByOrgMemberIDs(ctx, ids)
		if err != nil {
			return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		resp.Allotments = mapDTOList(rows)
		return resp, nil
	}

	if query.TargetType != "" && query.TargetID != nil {
		rows, err := repo.ListByTarget(ctx, query.TargetType, *query.TargetID)
		if err != nil {
			return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		filtered := make([]models.StaffAllotmentDTO, 0, len(rows))
		for i := range rows {
			if err := s.authorize(principal, "staff.read", &rows[i].OrgID); err != nil {
				continue
			}
			filtered = append(filtered, mapDTO(&rows[i]))
		}
		resp.Allotments = filtered
		return resp, nil
	}

	if query.VenueID != nil {
		rows, err := repo.ListByVenueID(ctx, *query.VenueID)
		if err != nil {
			return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		filtered := make([]models.StaffAllotmentDTO, 0, len(rows))
		for i := range rows {
			if err := s.authorize(principal, "staff.read", &rows[i].OrgID); err != nil {
				continue
			}
			filtered = append(filtered, mapDTO(&rows[i]))
		}
		resp.Allotments = filtered
		return resp, nil
	}

	if query.OrgID == nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("org_id, venue_id, target, or mine=true is required"))
	}
	if err := s.authorize(principal, "staff.read", query.OrgID); err != nil {
		return resp, err
	}
	rows, err := repo.ListByOrgID(ctx, *query.OrgID)
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	resp.Allotments = mapDTOList(rows)
	return resp, nil
}
