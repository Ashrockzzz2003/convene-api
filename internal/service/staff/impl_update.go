package staff

import (
	"context"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/staff"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/staff"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

func (s *impl) Update(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	req *models.UpdateUserRequest,
) (models.UserDTO, error) {
	var out models.UserDTO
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

	memberships, err := s.store.GetStaffRepo().ListMembershipsForUsers(ctx, []uuid.UUID{id})
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if !s.isGlobalAdmin(principal) && !s.canViewUser(principal, memberships) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}

	err = s.inTx(ctx, func(txs *impl) error {
		now := time.Now().UTC()
		if req.Name != nil || req.Phone != nil || req.Type != nil || req.ConferenceRole != nil || req.Affiliation != nil {
			var name *string
			if req.Name != nil {
				n := strings.TrimSpace(*req.Name)
				name = &n
			}
			var phone *string
			if req.Phone != nil {
				p := strings.TrimSpace(*req.Phone)
				phone = &p
			}
			var userType *string
			if req.Type != nil {
				t, err := models.NormalizeUserType(*req.Type)
				if err != nil {
					return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
						SetCustAppError(custerr.SetMessage(err.Error()))
				}
				userType = &t
			}
			profile := repo.UpdateProfileParams{
				ID:       id,
				Name:     name,
				Phone:    phone,
				UserType: userType,
				Now:      now,
			}
			if req.ConferenceRole != nil {
				role, err := models.NormalizeConferenceRole(*req.ConferenceRole)
				if err != nil {
					return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
						SetCustAppError(custerr.SetMessage(err.Error()))
				}
				profile.UpdateConferenceRole = true
				profile.ConferenceRole = role
			}
			if req.Affiliation != nil {
				a := strings.TrimSpace(*req.Affiliation)
				profile.UpdateAffiliation = true
				if a != "" {
					profile.Affiliation = &a
				}
			}
			user, err = txs.store.GetStaffRepo().UpdateUserProfile(ctx, profile)
			if err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
		}

		for _, orgID := range req.AddOrgIDs {
			if err := txs.assertOrgWrite(principal, orgID); err != nil {
				return err
			}
			slug, err := txs.store.GetStaffRepo().GetOrgSlug(ctx, orgID)
			if err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
			if slug == "" {
				return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
			}
			if _, err := txs.store.GetStaffRepo().EnsureOrgMembership(ctx, repo.EnsureMembershipParams{
				MemberID: idutils.NewUUID(),
				OrgID:    orgID,
				UserID:   id,
				Now:      now,
			}); err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
		}

		if len(req.RemoveOrgIDs) > 0 {
			memberships, err = txs.store.GetStaffRepo().ListMembershipsForUsers(ctx, []uuid.UUID{id})
			if err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
			byOrg := map[uuid.UUID]repo.OrgMembership{}
			for _, m := range memberships {
				byOrg[m.OrgID] = m
			}
			for _, orgID := range req.RemoveOrgIDs {
				if err := txs.assertOrgWrite(principal, orgID); err != nil {
					return err
				}
				m, ok := byOrg[orgID]
				if !ok {
					continue
				}
				if err := txs.store.GetStaffRepo().DetachOrgMembership(ctx, m.OrgMemberID, now); err != nil {
					return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
						SetCustAppError(custerr.SetErr(err))
				}
			}
		}

		user, err = txs.store.GetStaffRepo().GetUserByID(ctx, id)
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		memberships, err = txs.store.GetStaffRepo().ListMembershipsForUsers(ctx, []uuid.UUID{id})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		generalAdmins, err := txs.store.GetStaffRepo().ListGeneralAdminUserIDs(ctx, []uuid.UUID{id})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out = mapDTO(user, memberships, "", generalAdmins[id])
		return nil
	})
	return out, err
}
