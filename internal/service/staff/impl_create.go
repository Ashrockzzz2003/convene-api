package staff

import (
	"context"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/staff"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/staff"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/userprovision"
	"github.com/google/uuid"
)

func (s *impl) Create(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.CreateUserRequest,
) (models.UserDTO, error) {
	var out models.UserDTO
	writeOrgs, err := s.orgsWithPermission(principal, "staff.write")
	if err != nil {
		return out, err
	}

	if req.IsGeneralAdmin && !principal.IsPlatformAdministrator {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}

	orgIDs := append([]uuid.UUID(nil), req.OrgIDs...)
	if !req.IsGeneralAdmin && len(orgIDs) == 0 && writeOrgs != nil {
		// Vertical admin with no org_ids: attach to all orgs they can write.
		orgIDs = append([]uuid.UUID(nil), writeOrgs...)
	}
	for _, orgID := range orgIDs {
		if err := s.assertOrgWrite(principal, orgID); err != nil {
			return out, err
		}
		slug, err := s.store.GetStaffRepo().GetOrgSlug(ctx, orgID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if slug == "" {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
	}

	email := textutils.NormalizeEmail(req.Email)
	name := strings.TrimSpace(req.Name)
	userType, err := models.NormalizeUserType(req.Type)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(err.Error()))
	}
	var conferenceRole *string
	if req.ConferenceRole != nil {
		conferenceRole, err = models.NormalizeConferenceRole(*req.ConferenceRole)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage(err.Error()))
		}
	}
	var affiliation *string
	if req.Affiliation != nil {
		a := strings.TrimSpace(*req.Affiliation)
		if a != "" {
			affiliation = &a
		}
	}
	orgRole := strings.TrimSpace(req.OrgRole)
	if orgRole == "" {
		orgRole = acl.RoleMember
	}
	if orgRole != acl.RoleMember && orgRole != acl.RoleAdmin {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST)
	}
	if orgRole == acl.RoleAdmin && !s.isGlobalAdmin(principal) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}

	var userID uuid.UUID
	var provisional string
	plainPassword := ""
	if req.DemoPassword {
		plainPassword = userprovision.DemoPassword
	}
	err = s.inTx(ctx, func(txs *impl) error {
		var err error
		userID, provisional, err = userprovision.EnsureVerifiedUserWithPassword(ctx, txs.store, name, email, plainPassword)
		if err != nil {
			return err
		}

		now := time.Now().UTC()
		profile := repo.UpdateProfileParams{
			ID:                   userID,
			Name:                 &name,
			UserType:             &userType,
			UpdateConferenceRole: req.ConferenceRole != nil,
			ConferenceRole:       conferenceRole,
			UpdateAffiliation:    req.Affiliation != nil,
			Affiliation:          affiliation,
			Now:                  now,
		}
		if req.DemoPassword {
			demo := true
			profile.DemoPassword = &demo
		}
		if req.Phone != nil {
			phone := strings.TrimSpace(*req.Phone)
			if phone != "" {
				profile.Phone = &phone
			}
		}
		if _, err := txs.store.GetStaffRepo().UpdateUserProfile(ctx, profile); err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}

		for _, orgID := range orgIDs {
			if _, err := txs.store.GetStaffRepo().EnsureOrgMembership(ctx, repo.EnsureMembershipParams{
				MemberID: idutils.NewUUID(),
				OrgID:    orgID,
				UserID:   userID,
				Role:     orgRole,
				Now:      now,
			}); err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
		}

		if req.IsGeneralAdmin {
			if err := txs.store.GetStaffRepo().EnsurePlatformRole(ctx, userID, acl.RoleGeneralAdmin, now); err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
		}

		user, err := txs.store.GetStaffRepo().GetUserByID(ctx, userID)
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		memberships, err := txs.store.GetStaffRepo().ListMembershipsForUsers(ctx, []uuid.UUID{userID})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out = mapDTO(user, memberships, provisional, req.IsGeneralAdmin)
		return nil
	})
	if err == nil {
		s.log.Info(ctx, "staff.create",
			logger.String("operation", "Create"),
			logger.String("user_id", userID.String()),
		)
	}
	return out, err
}
