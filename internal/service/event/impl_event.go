package event

import (
	"context"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/event"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/event"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

func (s *impl) List(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	query models.ListEventsQuery,
) (models.ListEventsResponse, error) {
	resp := models.ListEventsResponse{Events: []models.EventDTO{}}
	orgID, err := s.hallOrgID(ctx)
	if err != nil {
		return resp, err
	}
	if err := s.authorize(principal, "event.read", &orgID); err != nil {
		return resp, err
	}
	rows, err := s.store.GetEventRepo().ListEventsByOrgID(ctx, orgID, query.VenueID)
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	out := make([]models.EventDTO, 0, len(rows))
	for i := range rows {
		dto, err := s.enrichEventListRow(ctx, &rows[i])
		if err != nil {
			return resp, err
		}
		out = append(out, dto)
	}
	resp.Events = out
	return resp, nil
}

func (s *impl) Create(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.CreateEventRequest,
) (models.EventDTO, error) {
	var out models.EventDTO
	orgID, err := s.hallOrgID(ctx)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "event.write", &orgID); err != nil {
		return out, err
	}
	venueName, err := s.requireHallVenue(ctx, req.VenueID, orgID)
	if err != nil {
		return out, err
	}
	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetEventRepo().InsertEvent(ctx, repo.InsertEventParams{
			ID:          idutils.NewUUID(),
			OrgID:       orgID,
			VenueID:     req.VenueID,
			Name:        strings.TrimSpace(req.Name),
			Description: strings.TrimSpace(req.Description),
			StartAt:     req.StartAt.UTC(),
			EndAt:       req.EndAt.UTC(),
			PosterURL:   req.PosterURL,
			CreatedAt:   now,
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out, err = txs.enrichEvent(ctx, row, venueName, true)
		return err
	})
	return out, err
}

func (s *impl) Get(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
) (models.EventDTO, error) {
	var out models.EventDTO
	ev, err := s.requireEvent(ctx, id)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "event.read", &ev.OrgID); err != nil {
		return out, err
	}
	venue, err := s.store.GetVenueRepo().GetVenueByID(ctx, ev.VenueID)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	venueName := ""
	if venue != nil {
		venueName = venue.Name
	}
	return s.enrichEvent(ctx, ev, venueName, true)
}

func (s *impl) Update(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	req *models.UpdateEventRequest,
) (models.EventDTO, error) {
	var out models.EventDTO
	ev, err := s.requireEvent(ctx, id)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "event.write", &ev.OrgID); err != nil {
		return out, err
	}

	venueID := ev.VenueID
	name := ev.Name
	description := ev.Description
	startAt := ev.StartAt
	endAt := ev.EndAt
	posterURL := ev.PosterURL

	if req.VenueID != nil {
		venueID = *req.VenueID
	}
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		description = strings.TrimSpace(*req.Description)
	}
	if req.StartAt != nil {
		startAt = req.StartAt.UTC()
	}
	if req.EndAt != nil {
		endAt = req.EndAt.UTC()
	}
	if req.PosterURL != nil {
		posterURL = req.PosterURL
	}
	if !endAt.After(startAt) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("end_at must be after start_at"))
	}

	venueName, err := s.requireHallVenue(ctx, venueID, ev.OrgID)
	if err != nil {
		return out, err
	}

	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetEventRepo().UpdateEvent(ctx, repo.UpdateEventParams{
			ID:          id,
			VenueID:     venueID,
			Name:        name,
			Description: description,
			StartAt:     startAt,
			EndAt:       endAt,
			PosterURL:   posterURL,
			UpdatedAt:   nowUTC(),
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if row == nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		out, err = txs.enrichEvent(ctx, row, venueName, true)
		return err
	})
	return out, err
}

func (s *impl) Delete(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
) error {
	ev, err := s.requireEvent(ctx, id)
	if err != nil {
		return err
	}
	if err := s.authorize(principal, "event.write", &ev.OrgID); err != nil {
		return err
	}
	count, err := s.store.GetEventRepo().CountEventEntriesByEventID(ctx, id)
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if count > 0 {
		return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("cannot delete event with gate entries"))
	}
	return s.inTx(ctx, func(txs *impl) error {
		if err := txs.store.GetEventRepo().DeleteEvent(ctx, id); err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		return nil
	})
}
