package transport

import (
	"context"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/transport"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/transport"
	"github.com/google/uuid"
)

const targetTypeTransportRequest = "transport_request"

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

func (s *impl) transportOrgID(ctx context.Context) (uuid.UUID, error) {
	org, err := s.store.GetTransportRepo().GetOrganizationBySlug(ctx, models.OrgSlugTransport)
	if err != nil {
		return uuid.Nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if org == nil {
		return uuid.Nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
			SetCustAppError(custerr.SetMessage("transport org not seeded"))
	}
	return org.ID, nil
}

func (s *impl) enrich(ctx context.Context, row *repo.TransportRequest) (models.TransportRequestDTO, error) {
	dto := mapDTO(row)
	allots, err := s.store.GetStaffAllotmentRepo().ListByTarget(ctx, targetTypeTransportRequest, row.ID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if len(allots) > 0 {
		summaries := make([]models.AllotmentSummaryDTO, 0, len(allots))
		for i := range allots {
			summaries = append(summaries, models.AllotmentSummaryDTO{
				ID:          allots[i].ID,
				OrgMemberID: allots[i].OrgMemberID,
				Title:       allots[i].Title,
				Description: allots[i].Description,
				Status:      allots[i].Status,
			})
		}
		dto.StaffAllotments = summaries
	}
	updates, err := s.store.GetStatusUpdateRepo().ListByTarget(ctx, targetTypeTransportRequest, row.ID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if len(updates) > 0 {
		u := updates[0]
		dto.LatestStatus = &models.StatusSummaryDTO{
			ID:        u.ID,
			Message:   u.Message,
			Severity:  u.Severity,
			CreatedAt: u.CreatedAt,
		}
	}
	return dto, nil
}

func mapDTO(row *repo.TransportRequest) models.TransportRequestDTO {
	var fleet *models.FleetDTO
	if row.FleetRegistration != nil || row.FleetDriverName != nil || row.FleetDriverContact != nil || row.FleetCarModel != nil {
		fleet = &models.FleetDTO{
			RegistrationNumber: deref(row.FleetRegistration),
			DriverName:         deref(row.FleetDriverName),
			DriverContact:      deref(row.FleetDriverContact),
			CarModel:           deref(row.FleetCarModel),
		}
	}
	return models.TransportRequestDTO{
		ID:                 row.ID,
		OrgID:              row.OrgID,
		Status:             row.Status,
		RequesterUserID:    row.RequesterUserID,
		GuestName:          row.GuestName,
		GuestEmail:         row.GuestEmail,
		Notes:              row.Notes,
		PickupLocation:     row.PickupLocation,
		PickupMapsURL:      row.PickupMapsURL,
		ExpectedAt:         row.ExpectedAt,
		Fleet:              fleet,
		CancellationReason: row.CancellationReason,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func normalizePickup(p string) string {
	return strings.ToUpper(strings.TrimSpace(p))
}

func ptr(s string) *string { return &s }

func nowUTC() time.Time { return time.Now().UTC() }
