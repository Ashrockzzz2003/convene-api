package staff

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/staff"
	"github.com/google/uuid"
)

func (s *impl) Delete(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
) (models.DeleteUserResponse, error) {
	var out models.DeleteUserResponse
	if _, err := s.orgsWithPermission(principal, "staff.write"); err != nil {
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

	now := time.Now().UTC()
	if s.isGlobalAdmin(principal) {
		if err := s.inTx(ctx, func(txs *impl) error {
			if err := txs.store.GetStaffRepo().SuspendUser(ctx, id, principal.UserID, "removed via staff directory", now); err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
			return nil
		}); err != nil {
			return out, err
		}
		out.Deleted = true
		return out, nil
	}

	writeOrgs, err := s.orgsWithPermission(principal, "staff.write")
	if err != nil {
		return out, err
	}
	memberships, err := s.store.GetStaffRepo().ListMembershipsForUsers(ctx, []uuid.UUID{id})
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	allow := map[uuid.UUID]struct{}{}
	for _, oid := range writeOrgs {
		allow[oid] = struct{}{}
	}
	detached := false
	if err := s.inTx(ctx, func(txs *impl) error {
		for _, m := range memberships {
			if _, ok := allow[m.OrgID]; !ok {
				continue
			}
			if err := txs.store.GetStaffRepo().DetachOrgMembership(ctx, m.OrgMemberID, now); err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
			detached = true
		}
		return nil
	}); err != nil {
		return out, err
	}
	if !detached {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	out.Deleted = true
	return out, nil
}
