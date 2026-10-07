package users

import (
	"context"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/acmcompute"
	accmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/users"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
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

func (s *impl) isGlobalAdmin(principal authmodels.AuthenticatedPrincipal) bool {
	return principal.IsPlatformAdministrator || principal.IsGeneralAdmin
}

// assertStaffRead allows platform/general admins, or anyone with staff.read
// on at least one org. Conference registrations are not a vertical desk.
func (s *impl) assertStaffRead(principal authmodels.AuthenticatedPrincipal) error {
	if s.isGlobalAdmin(principal) {
		return nil
	}
	catalog := acl.Global()
	if catalog == nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL)
	}
	ap := toACLPrincipal(principal)
	for _, m := range principal.Memberships {
		orgID := m.OrgID
		if catalog.Authorize(ap, "staff.read", &orgID) {
			return nil
		}
	}
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
}

func (s *impl) assertStaffWrite(principal authmodels.AuthenticatedPrincipal) error {
	if s.isGlobalAdmin(principal) {
		return nil
	}
	catalog := acl.Global()
	if catalog == nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL)
	}
	ap := toACLPrincipal(principal)
	for _, m := range principal.Memberships {
		orgID := m.OrgID
		if catalog.Authorize(ap, "staff.write", &orgID) {
			return nil
		}
	}
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
}

func internalErr(err error) error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
		SetCustAppError(custerr.SetErr(err))
}

func acmUnavailable() error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_SERVICE_UNAVAILABLE).
		SetCustAppError(custerr.SetMessage("acm compute database is not configured"))
}

func (s *impl) stayByEmail(ctx context.Context) (map[string]*repo.Allotment, error) {
	out := map[string]*repo.Allotment{}
	org, err := s.store.GetAccommodationRepo().GetOrganizationBySlug(ctx, accmodels.OrgSlugAccommodation)
	if err != nil {
		return nil, internalErr(err)
	}
	if org == nil {
		return out, nil
	}
	lives, err := s.store.GetAccommodationRepo().ListActiveAllotmentsByOrgID(ctx, org.ID, time.Now().UTC())
	if err != nil {
		return nil, internalErr(err)
	}
	for i := range lives {
		email := textutils.NormalizeEmail(lives[i].GuestEmail)
		if email == "" {
			continue
		}
		out[email] = &lives[i]
	}
	return out, nil
}

func registrationDTO(att acmcompute.Attendee, stay *repo.Allotment) models.RegistrationDTO {
	ids := att.RegistrationTxnIDs
	if ids == nil {
		ids = []string{}
	}
	dto := models.RegistrationDTO{
		Email:                      att.Email,
		Name:                       att.Name,
		Phone:                      att.Phone,
		Category:                   att.Category,
		Status:                     att.Status,
		RegistrationTransactionIDs: ids,
	}
	if stay == nil {
		return dto
	}
	dto.Stay = &models.RegistrationStayDTO{
		AllotmentID: stay.ID,
		RoomID:      stay.RoomID,
		Status:      stay.Status,
		Source:      stay.Source,
		CheckInAt:   stay.CheckInAt,
		CheckOutAt:  stay.CheckOutAt,
	}
	return dto
}

func registrationMatches(dto models.RegistrationDTO, needle string) bool {
	if strings.Contains(strings.ToLower(dto.Name), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(dto.Email), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(dto.Category), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(dto.Status), needle) {
		return true
	}
	if dto.Phone != nil && strings.Contains(strings.ToLower(*dto.Phone), needle) {
		return true
	}
	for _, id := range dto.RegistrationTransactionIDs {
		if strings.Contains(strings.ToLower(id), needle) {
			return true
		}
	}
	return false
}
