package staff

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/staff"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/staff"
	"github.com/google/uuid"
)

func (s *impl) List(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	query models.ListUsersQuery,
) (models.ListUsersResponse, error) {
	var out models.ListUsersResponse
	allowedOrgs, err := s.orgsWithPermission(principal, "staff.read")
	if err != nil {
		return out, err
	}

	var users []repo.User
	if allowedOrgs == nil {
		// global admin
		if query.OrgID != nil {
			users, err = s.store.GetStaffRepo().ListUsersByOrgIDs(ctx, []uuid.UUID{*query.OrgID})
		} else {
			users, err = s.store.GetStaffRepo().ListUsers(ctx)
		}
	} else {
		orgIDs := allowedOrgs
		if query.OrgID != nil {
			ok := false
			for _, id := range allowedOrgs {
				if id == *query.OrgID {
					ok = true
					break
				}
			}
			if !ok {
				return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
			}
			orgIDs = []uuid.UUID{*query.OrgID}
		}
		users, err = s.store.GetStaffRepo().ListUsersByOrgIDs(ctx, orgIDs)
	}
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	users = filterUsers(users, query.Q)
	memberships, err := s.loadMemberships(ctx, users)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	ids := make([]uuid.UUID, 0, len(users))
	for i := range users {
		ids = append(ids, users[i].ID)
	}
	generalAdmins, err := s.store.GetStaffRepo().ListGeneralAdminUserIDs(ctx, ids)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	out.Users = make([]models.UserDTO, 0, len(users))
	for i := range users {
		out.Users = append(out.Users, mapDTO(&users[i], memberships, "", generalAdmins[users[i].ID]))
	}
	return out, nil
}
