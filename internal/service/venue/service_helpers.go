package venue

import (
	"context"
	"encoding/json"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	venuerepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/venue"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/venue"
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

func (s *impl) validateMetaForOrg(ctx context.Context, orgID uuid.UUID, meta json.RawMessage) error {
	if len(meta) == 0 || string(meta) == "null" {
		return nil
	}
	org, err := s.store.GetVenueRepo().GetOrganizationByID(ctx, orgID)
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if org == nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if org.Slug != "food" {
		return nil
	}
	if err := models.ValidateFoodMeta(meta); err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetErr(err))
	}
	return nil
}

func mapDTO(v *venuerepo.Venue) models.VenueDTO {
	return models.VenueDTO{
		ID:          v.ID,
		OrgID:       v.OrgID,
		Name:        v.Name,
		Description: v.Description,
		Meta:        v.Meta,
		IsHidden:    v.IsHidden,
		CreatedAt:   v.CreatedAt,
		UpdatedAt:   v.UpdatedAt,
	}
}
