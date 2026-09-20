package staff

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/staff"
	"github.com/google/uuid"
)

func (s *impl) Get(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
) (models.UserDTO, error) {
	var out models.UserDTO
	if _, err := s.orgsWithPermission(principal, "staff.read"); err != nil {
		return out, err
	}
	user, err := s.store.GetStaffRepo().GetUserByID(ctx, id)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if user == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	memberships, err := s.store.GetStaffRepo().ListMembershipsForUsers(ctx, []uuid.UUID{id})
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if !s.canViewUser(principal, memberships) {
		// Global admins always can; vertical without shared org cannot see guests.
		if !s.isGlobalAdmin(principal) {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
	}
	generalAdmins, err := s.store.GetStaffRepo().ListGeneralAdminUserIDs(ctx, []uuid.UUID{id})
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	return mapDTO(user, memberships, "", generalAdmins[id]), nil
}
