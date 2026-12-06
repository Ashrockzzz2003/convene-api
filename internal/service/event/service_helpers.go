package event

import (
	"context"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/event"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/event"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/userprovision"
	"github.com/google/uuid"
)

const targetTypeEvent = "event"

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

func (s *impl) hallOrgID(ctx context.Context) (uuid.UUID, error) {
	org, err := s.store.GetEventRepo().GetOrganizationBySlug(ctx, models.OrgSlugHall)
	if err != nil {
		return uuid.Nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if org == nil {
		return uuid.Nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
			SetCustAppError(custerr.SetMessage("hall org not seeded"))
	}
	return org.ID, nil
}

func (s *impl) requireEvent(ctx context.Context, eventID uuid.UUID) (*repo.Event, error) {
	ev, err := s.store.GetEventRepo().GetEventByID(ctx, eventID)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if ev == nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	return ev, nil
}

func (s *impl) requireHallVenue(ctx context.Context, venueID, hallOrgID uuid.UUID) (string, error) {
	venue, err := s.store.GetVenueRepo().GetVenueByID(ctx, venueID)
	if err != nil {
		return "", custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if venue == nil {
		return "", custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if venue.OrgID != hallOrgID {
		return "", custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("venue must belong to the hall organization"))
	}
	return venue.Name, nil
}

func (s *impl) enrichEvent(
	ctx context.Context,
	ev *repo.Event,
	venueName string,
	includeSpeakers bool,
) (models.EventDTO, error) {
	dto := mapEventDTO(ev, venueName)

	count, err := s.store.GetEventRepo().CountEventSpeakersByEventID(ctx, ev.ID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	dto.SpeakerCount = int(count)

	if includeSpeakers {
		speakers, err := s.store.GetEventRepo().ListSpeakersByEventID(ctx, ev.ID)
		if err != nil {
			return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out := make([]models.SpeakerDTO, 0, len(speakers))
		for i := range speakers {
			sp, err := s.enrichSpeaker(ctx, &speakers[i])
			if err != nil {
				return dto, err
			}
			out = append(out, sp)
		}
		dto.Speakers = out
		dto.SpeakerCount = len(out)
	}

	staff, err := s.staffSummaries(ctx, ev.ID)
	if err != nil {
		return dto, err
	}
	dto.StaffAllotments = staff

	latest, err := s.latestStatus(ctx, ev.ID)
	if err != nil {
		return dto, err
	}
	dto.LatestStatus = latest

	return dto, nil
}

func (s *impl) enrichEventListRow(ctx context.Context, row *repo.EventListRow) (models.EventDTO, error) {
	ev := &repo.Event{
		ID:          row.ID,
		OrgID:       row.OrgID,
		VenueID:     row.VenueID,
		Name:        row.Name,
		Description: row.Description,
		StartAt:     row.StartAt,
		EndAt:       row.EndAt,
		PosterURL:   row.PosterURL,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
	return s.enrichEvent(ctx, ev, row.VenueName, false)
}

func (s *impl) enrichSpeaker(ctx context.Context, sp *repo.Speaker) (models.SpeakerDTO, error) {
	dto := mapSpeakerDTO(sp)

	transport, err := s.speakerTransport(ctx, sp.UserID)
	if err != nil {
		return dto, err
	}
	dto.Transport = transport

	accommodation, err := s.speakerAccommodation(ctx, sp.UserID)
	if err != nil {
		return dto, err
	}
	dto.Accommodation = accommodation

	return dto, nil
}

func (s *impl) speakerTransport(ctx context.Context, userID uuid.UUID) (models.SpeakerTransportDTO, error) {
	active, err := s.store.GetTransportRepo().GetActiveByRequester(ctx, userID)
	if err != nil {
		return models.SpeakerTransportDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if active == nil {
		return models.SpeakerTransportDTO{Status: models.TransportStatusNone}, nil
	}
	status := models.TransportStatusNew
	if active.Pickup.Status != nil && strings.EqualFold(*active.Pickup.Status, models.TransportStatusAllotted) {
		status = models.TransportStatusAllotted
	} else if active.Drop.Status != nil && strings.EqualFold(*active.Drop.Status, models.TransportStatusAllotted) {
		status = models.TransportStatusAllotted
	}
	id := active.ID
	return models.SpeakerTransportDTO{
		Status:    status,
		RequestID: &id,
	}, nil
}

func (s *impl) speakerAccommodation(ctx context.Context, userID uuid.UUID) (models.SpeakerAccommodationDTO, error) {
	allot, err := s.store.GetAccommodationRepo().GetActiveAllotmentByUserID(ctx, userID, nowUTC())
	if err != nil {
		return models.SpeakerAccommodationDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if allot != nil {
		out := models.SpeakerAccommodationDTO{
			State:      models.AccommodationStateAllotted,
			CheckInAt:  &allot.CheckInAt,
			CheckOutAt: &allot.CheckOutAt,
		}
		room, err := s.store.GetAccommodationRepo().GetRoomByID(ctx, allot.RoomID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if room != nil {
			out.RoomNumber = &room.Number
			pool, err := s.store.GetAccommodationRepo().GetPoolByID(ctx, room.PoolID)
			if err != nil {
				return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
			if pool != nil {
				out.PoolName = &pool.Name
			}
		}
		return out, nil
	}

	open, err := s.store.GetAccommodationRepo().GetOpenRequestByUserID(ctx, userID)
	if err != nil {
		return models.SpeakerAccommodationDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if open != nil {
		return models.SpeakerAccommodationDTO{
			State:      models.AccommodationStateRequested,
			CheckInAt:  &open.CheckInAt,
			CheckOutAt: &open.CheckOutAt,
		}, nil
	}
	return models.SpeakerAccommodationDTO{State: models.AccommodationStateNotRequested}, nil
}

func (s *impl) staffSummaries(ctx context.Context, eventID uuid.UUID) ([]models.StaffAllotmentSummaryDTO, error) {
	rows, err := s.store.GetStaffAllotmentRepo().ListByTarget(ctx, targetTypeEvent, eventID)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if len(rows) == 0 {
		return nil, nil
	}
	out := make([]models.StaffAllotmentSummaryDTO, 0, len(rows))
	for i := range rows {
		out = append(out, models.StaffAllotmentSummaryDTO{
			ID:          rows[i].ID,
			OrgMemberID: rows[i].OrgMemberID,
			Title:       rows[i].Title,
			Description: rows[i].Description,
			Status:      rows[i].Status,
		})
	}
	return out, nil
}

func (s *impl) latestStatus(ctx context.Context, eventID uuid.UUID) (*models.StatusSummaryDTO, error) {
	updates, err := s.store.GetStatusUpdateRepo().ListByTarget(ctx, targetTypeEvent, eventID)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if len(updates) == 0 {
		return nil, nil
	}
	u := updates[0]
	return &models.StatusSummaryDTO{
		ID:        u.ID,
		Message:   u.Message,
		Severity:  u.Severity,
		CreatedAt: u.CreatedAt,
	}, nil
}

func (s *impl) resolveGuestRequester(ctx context.Context, name, email string) (uuid.UUID, string, error) {
	return userprovision.EnsureVerifiedUser(ctx, s.store, name, email)
}

func mapEventDTO(ev *repo.Event, venueName string) models.EventDTO {
	return models.EventDTO{
		ID:          ev.ID,
		OrgID:       ev.OrgID,
		VenueID:     ev.VenueID,
		VenueName:   venueName,
		Name:        ev.Name,
		Description: ev.Description,
		StartAt:     ev.StartAt,
		EndAt:       ev.EndAt,
		PosterURL:   ev.PosterURL,
		CreatedAt:   ev.CreatedAt,
		UpdatedAt:   ev.UpdatedAt,
	}
}

func mapSpeakerDTO(sp *repo.Speaker) models.SpeakerDTO {
	return models.SpeakerDTO{
		ID:        sp.ID,
		EventID:   sp.EventID,
		UserID:    sp.UserID,
		Name:      sp.Name,
		Email:     sp.Email,
		Title:     sp.Title,
		CreatedAt: sp.CreatedAt,
		UpdatedAt: sp.UpdatedAt,
	}
}

func mapRegistrationDTO(r *repo.Registration) models.RegistrationDTO {
	return models.RegistrationDTO{
		ID:           r.ID,
		EventID:      r.EventID,
		Name:         r.Name,
		Email:        r.Email,
		Organization: r.Organization,
		CreatedAt:    r.CreatedAt,
	}
}

func mapEntryDTO(e *repo.Entry) models.EntryDTO {
	return models.EntryDTO{
		ID:             e.ID,
		EventID:        e.EventID,
		Kind:           e.Kind,
		RegistrationID: e.RegistrationID,
		AttendeeName:   e.AttendeeName,
		Email:          e.Email,
		Organization:   e.Organization,
		GateNote:       e.GateNote,
		EnteredBy:      e.EnteredBy,
		EnteredAt:      e.EnteredAt,
		UpdatedAt:      e.UpdatedAt,
	}
}

func nowUTC() time.Time { return time.Now().UTC() }
