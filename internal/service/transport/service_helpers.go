package transport

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	staffrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/staff"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/transport"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/transport"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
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

func invalidReq(msg string) error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
		SetCustAppError(custerr.SetMessage(msg))
}

func internalErr(err error) error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
		SetCustAppError(custerr.SetErr(err))
}

// loadRequestForWrite loads a request and checks permission. Returns nil,err when not found / forbidden.
func (s *impl) loadRequestForWrite(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	permission string,
) (*repo.TransportRequest, error) {
	existing, err := s.store.GetTransportRepo().GetRequestByID(ctx, id)
	if err != nil {
		return nil, internalErr(err)
	}
	if existing == nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if err := s.authorize(principal, permission, &existing.OrgID); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *impl) saveLegs(
	ctx context.Context,
	existing *repo.TransportRequest,
	pickup, drop repo.LegFields,
) (*repo.TransportRequest, error) {
	row, err := s.store.GetTransportRepo().UpdateRequest(ctx, repo.UpdateRequestParams{
		ID:               existing.ID,
		Pickup:           pickup,
		Drop:             drop,
		FromPickupStatus: existing.Pickup.Status,
		FromDropStatus:   existing.Drop.Status,
		UpdatedAt:        nowUTC(),
	})
	if err != nil {
		return nil, internalErr(err)
	}
	if row == nil {
		return nil, invalidReq("request changed concurrently")
	}
	return row, nil
}

func legRef(pickup, drop *repo.LegFields, legName string) *repo.LegFields {
	if models.NormalizeLeg(legName) == models.LegDrop {
		return drop
	}
	return pickup
}

func (s *impl) enrich(ctx context.Context, row *repo.TransportRequest) (models.TransportRequestDTO, error) {
	dto := mapDTO(row)
	allots, err := s.store.GetStaffAllotmentRepo().ListByTarget(ctx, targetTypeTransportRequest, row.ID)
	if err != nil {
		return dto, internalErr(err)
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
		return dto, internalErr(err)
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

// enrichOne is enrich plus guest type/conference_role for single-request responses.
func (s *impl) enrichOne(ctx context.Context, row *repo.TransportRequest) (models.TransportRequestDTO, error) {
	dto, err := s.enrich(ctx, row)
	if err != nil {
		return dto, err
	}
	dtos := []models.TransportRequestDTO{dto}
	if err := s.attachGuestProfiles(ctx, dtos); err != nil {
		return dto, err
	}
	return dtos[0], nil
}

// attachGuestProfiles fills type / conference_role from user rows matched by guest_email.
func (s *impl) attachGuestProfiles(ctx context.Context, dtos []models.TransportRequestDTO) error {
	if len(dtos) == 0 {
		return nil
	}
	seen := map[string]struct{}{}
	emails := make([]string, 0, len(dtos))
	for i := range dtos {
		email := textutils.NormalizeEmail(dtos[i].GuestEmail)
		if email == "" {
			continue
		}
		if _, ok := seen[email]; ok {
			continue
		}
		seen[email] = struct{}{}
		emails = append(emails, email)
	}
	if len(emails) == 0 {
		return nil
	}
	profiles, err := s.store.GetStaffRepo().ListUserProfilesByEmails(ctx, emails)
	if err != nil {
		return internalErr(err)
	}
	byEmail := make(map[string]staffrepo.UserProfileByEmail, len(profiles))
	for _, p := range profiles {
		byEmail[p.EmailNormalized] = p
	}
	for i := range dtos {
		email := textutils.NormalizeEmail(dtos[i].GuestEmail)
		p, ok := byEmail[email]
		if !ok {
			continue
		}
		dtos[i].Type = p.UserType
		dtos[i].ConferenceRole = p.ConferenceRole
	}
	return nil
}

func mapDTO(row *repo.TransportRequest) models.TransportRequestDTO {
	return models.TransportRequestDTO{
		ID:              row.ID,
		OrgID:           row.OrgID,
		DerivedStatus:   models.DeriveStatus(row.Pickup.Status, row.Drop.Status),
		RequesterUserID: row.RequesterUserID,
		GuestName:       row.GuestName,
		GuestEmail:      row.GuestEmail,
		Notes:           row.Notes,
		Pickup:          mapLegDTO(row.Pickup),
		Drop:            mapLegDTO(row.Drop),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}

func mapLegDTO(leg repo.LegFields) *models.LegDTO {
	if leg.Status == nil {
		return nil
	}
	var fleet *models.FleetDTO
	if leg.FleetRegistration != nil || leg.FleetDriverName != nil || leg.FleetDriverContact != nil || leg.FleetCarModel != nil {
		fleet = &models.FleetDTO{
			RegistrationNumber: deref(leg.FleetRegistration),
			DriverName:         deref(leg.FleetDriverName),
			DriverContact:      deref(leg.FleetDriverContact),
			CarModel:           deref(leg.FleetCarModel),
		}
	}
	expected := time.Time{}
	if leg.ExpectedAt != nil {
		expected = *leg.ExpectedAt
	}
	return &models.LegDTO{
		Status:             *leg.Status,
		Location:           deref(leg.Location),
		CampusLocation:     campusOrCollege(leg.CampusLocation),
		MapsURL:            leg.MapsURL,
		ExpectedAt:         expected,
		CabType:            leg.CabType,
		Fleet:              fleet,
		DistanceKm:         leg.DistanceKm,
		CancellationReason: leg.CancellationReason,
		ChangeRequest:      mapChangeRequestDTO(leg),
	}
}

func mapChangeRequestDTO(leg repo.LegFields) *models.ChangeRequestDTO {
	if leg.ChangeIntent == nil || strings.TrimSpace(*leg.ChangeIntent) == "" {
		return nil
	}
	out := &models.ChangeRequestDTO{
		Intent:  *leg.ChangeIntent,
		Message: deref(leg.ChangeMessage),
	}
	if leg.ChangeRequestedAt != nil {
		out.RequestedAt = *leg.ChangeRequestedAt
	}
	if leg.ChangeProposedLocation != nil || leg.ChangeProposedExpectedAt != nil {
		sched := &models.ScheduleLegBody{
			Location: deref(leg.ChangeProposedLocation),
			MapsURL:  leg.ChangeProposedMapsURL,
		}
		if leg.ChangeProposedExpectedAt != nil {
			sched.ExpectedAt = *leg.ChangeProposedExpectedAt
		}
		out.ProposedSchedule = sched
	}
	return out
}

func campusOrCollege(s *string) string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return models.LocationCollege
	}
	return *s
}

func scheduleToLeg(s *models.ScheduleLegBody, guest bool) repo.LegFields {
	if s == nil {
		return repo.LegFields{}
	}
	status := models.LegStatusScheduled
	loc := models.NormalizeLocation(s.Location)
	exp := s.ExpectedAt.UTC()
	campus := models.LocationCollege
	if !guest {
		campus = resolveCampusLocation(s.CampusLocation)
	}
	return repo.LegFields{
		Status:         &status,
		Location:       &loc,
		CampusLocation: &campus,
		MapsURL:        s.MapsURL,
		ExpectedAt:     &exp,
	}
}

func resolveCampusLocation(raw *string) string {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return models.LocationCollege
	}
	return models.NormalizeLocation(*raw)
}

func cloneLeg(leg repo.LegFields) repo.LegFields {
	return repo.LegFields{
		Status:                       cloneStr(leg.Status),
		Location:                     cloneStr(leg.Location),
		CampusLocation:               cloneStr(leg.CampusLocation),
		MapsURL:                      cloneStr(leg.MapsURL),
		ExpectedAt:                   cloneTime(leg.ExpectedAt),
		FleetRegistration:            cloneStr(leg.FleetRegistration),
		FleetDriverName:              cloneStr(leg.FleetDriverName),
		FleetDriverContact:           cloneStr(leg.FleetDriverContact),
		FleetCarModel:                cloneStr(leg.FleetCarModel),
		CabType:                      cloneStr(leg.CabType),
		DistanceKm:                   cloneFloat(leg.DistanceKm),
		CancellationReason:           cloneStr(leg.CancellationReason),
		ChangeIntent:                 cloneStr(leg.ChangeIntent),
		ChangeMessage:                cloneStr(leg.ChangeMessage),
		ChangeProposedLocation:       cloneStr(leg.ChangeProposedLocation),
		ChangeProposedMapsURL:        cloneStr(leg.ChangeProposedMapsURL),
		ChangeProposedExpectedAt:     cloneTime(leg.ChangeProposedExpectedAt),
		ChangeRequestedAt:            cloneTime(leg.ChangeRequestedAt),
	}
}

func clearChangeRequest(leg *repo.LegFields) {
	leg.ChangeIntent = nil
	leg.ChangeMessage = nil
	leg.ChangeProposedLocation = nil
	leg.ChangeProposedMapsURL = nil
	leg.ChangeProposedExpectedAt = nil
	leg.ChangeRequestedAt = nil
}

func clearFleet(leg *repo.LegFields) {
	leg.FleetRegistration = nil
	leg.FleetDriverName = nil
	leg.FleetDriverContact = nil
	leg.FleetCarModel = nil
	leg.CabType = nil
}

func applySchedule(leg *repo.LegFields, s *models.ScheduleLegBody, guest bool) error {
	if leg.Status != nil && *leg.Status == models.LegStatusDone {
		return invalidReq("cannot reschedule a DONE leg")
	}
	status := models.LegStatusScheduled
	if leg.Status == nil || *leg.Status == models.LegStatusCancelled {
		leg.Status = &status
		leg.CancellationReason = nil
	}
	loc := models.NormalizeLocation(s.Location)
	exp := s.ExpectedAt.UTC()
	leg.Location = &loc
	leg.MapsURL = s.MapsURL
	leg.ExpectedAt = &exp
	if guest {
		college := models.LocationCollege
		leg.CampusLocation = &college
	} else {
		campus := resolveCampusLocation(s.CampusLocation)
		leg.CampusLocation = &campus
	}
	return nil
}

// applyLegStatus mutates leg for a PATCH status transition. Allotment must use Allot, not Patch.
func applyLegStatus(leg *repo.LegFields, next string, req *models.PatchTransportRequest) error {
	from := ""
	if leg.Status != nil {
		from = *leg.Status
	}
	if from == "" && next != models.LegStatusScheduled {
		return invalidReq("schedule the leg before transitioning status")
	}
	if err := validateLegTransition(from, next); err != nil {
		return err
	}
	switch next {
	case models.LegStatusDone:
		km := req.DistanceKm
		if km == nil {
			km = leg.DistanceKm
		}
		if km == nil || *km <= 0 {
			return invalidReq("distance_km > 0 is required when marking DONE")
		}
		leg.DistanceKm = km
	case models.LegStatusCancelled:
		reason := req.CancellationReason
		if reason == nil {
			reason = leg.CancellationReason
		}
		if reason == nil || strings.TrimSpace(*reason) == "" {
			return invalidReq("cancellation_reason is required when cancelling")
		}
		leg.CancellationReason = reason
	case models.LegStatusScheduled:
		clearFleet(leg)
		if from == models.LegStatusCancelled {
			leg.CancellationReason = nil
		}
	}
	leg.Status = &next
	return nil
}

func validateLegTransition(from, to string) error {
	if from == to {
		return nil
	}
	// ALLOTTED is only set via Allot endpoint (needs cab_type + fleet).
	ok := false
	switch from {
	case "":
		ok = to == models.LegStatusScheduled
	case models.LegStatusScheduled:
		ok = to == models.LegStatusCancelled
	case models.LegStatusAllotted:
		ok = to == models.LegStatusDone || to == models.LegStatusCancelled || to == models.LegStatusScheduled
	case models.LegStatusCancelled:
		ok = to == models.LegStatusScheduled
	case models.LegStatusDone:
		ok = false
	}
	if !ok {
		return invalidReq(fmt.Sprintf("invalid status transition from %s to %s", from, to))
	}
	return nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func cloneStr(s *string) *string {
	if s == nil {
		return nil
	}
	v := *s
	return &v
}

func cloneTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := *t
	return &v
}

func cloneFloat(f *float64) *float64 {
	if f == nil {
		return nil
	}
	v := *f
	return &v
}

func ptr(s string) *string { return &s }

func nowUTC() time.Time { return time.Now().UTC() }
