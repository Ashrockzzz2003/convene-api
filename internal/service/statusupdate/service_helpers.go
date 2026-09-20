package statusupdate

import (
	"encoding/json"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/statusupdate"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/statusupdate"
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

func mapDTO(row *repo.StatusUpdate) models.StatusUpdateDTO {
	meta := row.Meta
	if len(meta) == 0 {
		meta = nil
	}
	return models.StatusUpdateDTO{
		ID:           row.ID,
		OrgID:        row.OrgID,
		TargetType:   row.TargetType,
		TargetID:     row.TargetID,
		Title:        row.Title,
		Message:      row.Message,
		Category:     row.Category,
		Severity:     row.Severity,
		Source:       row.Source,
		AuthorUserID: row.AuthorUserID,
		Meta:         json.RawMessage(meta),
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}

func mapDTOList(rows []repo.StatusUpdate) []models.StatusUpdateDTO {
	out := make([]models.StatusUpdateDTO, 0, len(rows))
	for i := range rows {
		out = append(out, mapDTO(&rows[i]))
	}
	return out
}

func normalizeOptional(s *string, fallback string) string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return fallback
	}
	return strings.ToUpper(strings.TrimSpace(*s))
}

func rejectIfAIGenerated(source string) error {
	if source == models.SourceAIGenerated {
		return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("AI_GENERATED status updates are read-only"))
	}
	return nil
}
