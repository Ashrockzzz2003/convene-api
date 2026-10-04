package staff

import (
	"context"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/staff"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/staff"
	"github.com/google/uuid"
)

func toACLPrincipal(p authmodels.AuthenticatedPrincipal) acl.Principal {
	ms := make([]acl.Membership, 0, len(p.Memberships))
	for _, m := range p.Memberships {
		ms = append(ms, acl.Membership{
			OrgID:   m.OrgID,
			OrgSlug: m.OrgSlug,
			Role:    m.Role,
		})
	}
	return acl.Principal{
		UserID:                  p.UserID,
		IsPlatformAdministrator: p.IsPlatformAdministrator,
		IsGeneralAdmin:          p.IsGeneralAdmin,
		Memberships:             ms,
	}
}

func (s *impl) authorize(principal authmodels.AuthenticatedPrincipal, permission string, orgID *uuid.UUID) error {
	catalog := acl.Global()
	if catalog == nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL)
	}
	if !catalog.Authorize(toACLPrincipal(principal), permission, orgID) {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	return nil
}

func (s *impl) isGlobalAdmin(principal authmodels.AuthenticatedPrincipal) bool {
	return principal.IsPlatformAdministrator || principal.IsGeneralAdmin
}

// orgsWithPermission returns org IDs where the principal has permission.
// For global admins, returns nil meaning "all orgs / unrestricted".
func (s *impl) orgsWithPermission(principal authmodels.AuthenticatedPrincipal, permission string) ([]uuid.UUID, error) {
	if s.isGlobalAdmin(principal) {
		return nil, nil
	}
	catalog := acl.Global()
	if catalog == nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL)
	}
	ap := toACLPrincipal(principal)
	seen := map[uuid.UUID]struct{}{}
	var out []uuid.UUID
	for _, m := range principal.Memberships {
		if _, ok := seen[m.OrgID]; ok {
			continue
		}
		if catalog.Authorize(ap, permission, &m.OrgID) {
			seen[m.OrgID] = struct{}{}
			out = append(out, m.OrgID)
		}
	}
	if len(out) == 0 {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	return out, nil
}

func (s *impl) assertOrgWrite(principal authmodels.AuthenticatedPrincipal, orgID uuid.UUID) error {
	return s.authorize(principal, "staff.write", &orgID)
}

func (s *impl) canViewUser(principal authmodels.AuthenticatedPrincipal, memberships []repo.OrgMembership) bool {
	if s.isGlobalAdmin(principal) {
		return true
	}
	allowed, err := s.orgsWithPermission(principal, "staff.read")
	if err != nil {
		return false
	}
	allow := map[uuid.UUID]struct{}{}
	for _, id := range allowed {
		allow[id] = struct{}{}
	}
	for _, m := range memberships {
		if _, ok := allow[m.OrgID]; ok {
			return true
		}
	}
	return false
}

func mapDTO(u *repo.User, orgs []repo.OrgMembership, provisional string, isGeneralAdmin bool) models.UserDTO {
	refs := make([]models.OrgRefDTO, 0, len(orgs))
	for _, o := range orgs {
		if o.UserID != u.ID {
			continue
		}
		refs = append(refs, models.OrgRefDTO{
			OrgID:    o.OrgID,
			OrgSlug:  o.OrgSlug,
			Role:     o.Role,
			MemberID: o.OrgMemberID,
		})
	}
	dto := models.UserDTO{
		ID:             u.ID,
		Name:           u.Name,
		Email:          u.EmailNormalized,
		Phone:          u.Phone,
		Type:           u.UserType,
		ConferenceRole: u.ConferenceRole,
		Affiliation:    u.Affiliation,
		DemoPassword:   u.DemoPassword,
		State:          u.State,
		IsGeneralAdmin: isGeneralAdmin,
		Orgs:           refs,
		CreatedAt:      u.CreatedAt,
		UpdatedAt:      u.UpdatedAt,
	}
	if provisional != "" {
		dto.ProvisionalPassword = &provisional
	}
	return dto
}

func filterUsers(users []repo.User, q string) []repo.User {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return users
	}
	out := make([]repo.User, 0, len(users))
	for i := range users {
		u := users[i]
		if strings.Contains(strings.ToLower(u.Name), q) ||
			strings.Contains(strings.ToLower(u.EmailNormalized), q) {
			out = append(out, u)
		}
	}
	return out
}

func (s *impl) loadMemberships(ctx context.Context, users []repo.User) ([]repo.OrgMembership, error) {
	ids := make([]uuid.UUID, 0, len(users))
	for i := range users {
		ids = append(ids, users[i].ID)
	}
	return s.store.GetStaffRepo().ListMembershipsForUsers(ctx, ids)
}
