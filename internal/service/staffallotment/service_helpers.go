package staffallotment

import (
	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/staffallotment"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/staffallotment"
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

func (s *impl) canAuthorize(principal authmodels.AuthenticatedPrincipal, permission string, orgID *uuid.UUID) bool {
	catalog := acl.Global()
	if catalog == nil {
		return false
	}
	return catalog.Authorize(toACLPrincipal(principal), permission, orgID)
}

func mapDTO(a *repo.StaffAllotment) models.StaffAllotmentDTO {
	return models.StaffAllotmentDTO{
		ID:          a.ID,
		OrgID:       a.OrgID,
		OrgMemberID: a.OrgMemberID,
		TargetType:  a.TargetType,
		TargetID:    a.TargetID,
		VenueID:     a.VenueID,
		Title:       a.Title,
		Description: a.Description,
		Status:      a.Status,
		StartAt:     a.StartAt,
		EndAt:       a.EndAt,
		CreatedAt:   a.CreatedAt,
		UpdatedAt:   a.UpdatedAt,
	}
}

func mapDTOList(rows []repo.StaffAllotment) []models.StaffAllotmentDTO {
	out := make([]models.StaffAllotmentDTO, 0, len(rows))
	for i := range rows {
		out = append(out, mapDTO(&rows[i]))
	}
	return out
}
