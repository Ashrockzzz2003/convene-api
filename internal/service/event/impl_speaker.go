package event

import (
	"context"
	"errors"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/event"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/event"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *impl) ListSpeakers(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	eventID uuid.UUID,
) (models.ListSpeakersResponse, error) {
	resp := models.ListSpeakersResponse{Speakers: []models.SpeakerDTO{}}
	ev, err := s.requireEvent(ctx, eventID)
	if err != nil {
		return resp, err
	}
	if err := s.authorize(principal, "event.read", &ev.OrgID); err != nil {
		return resp, err
	}
	rows, err := s.store.GetEventRepo().ListSpeakersByEventID(ctx, eventID)
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	out := make([]models.SpeakerDTO, 0, len(rows))
	for i := range rows {
		dto, err := s.enrichSpeaker(ctx, &rows[i])
		if err != nil {
			return resp, err
		}
		out = append(out, dto)
	}
	resp.Speakers = out
	return resp, nil
}

func (s *impl) CreateSpeaker(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	eventID uuid.UUID,
	req *models.CreateSpeakerRequest,
) (models.SpeakerDTO, error) {
	var out models.SpeakerDTO
	ev, err := s.requireEvent(ctx, eventID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "event.write", &ev.OrgID); err != nil {
		return out, err
	}
	name := strings.TrimSpace(req.Name)
	email := textutils.NormalizeEmail(req.Email)
	var title *string
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t != "" {
			title = &t
		}
	}
	err = s.inTx(ctx, func(txs *impl) error {
		userID, _, err := txs.resolveGuestRequester(ctx, name, email)
		if err != nil {
			return err
		}
		row, err := txs.store.GetEventRepo().InsertSpeaker(ctx, repo.InsertSpeakerParams{
			ID:        idutils.NewUUID(),
			EventID:   eventID,
			UserID:    userID,
			Name:      name,
			Email:     email,
			Title:     title,
			CreatedAt: nowUTC(),
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
					SetCustAppError(custerr.SetMessage("speaker email already exists for this event"))
			}
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out, err = txs.enrichSpeaker(ctx, row)
		return err
	})
	return out, err
}

func (s *impl) UpdateSpeaker(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	eventID, speakerID uuid.UUID,
	req *models.UpdateSpeakerRequest,
) (models.SpeakerDTO, error) {
	var out models.SpeakerDTO
	ev, err := s.requireEvent(ctx, eventID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "event.write", &ev.OrgID); err != nil {
		return out, err
	}
	existing, err := s.store.GetEventRepo().GetSpeakerByID(ctx, speakerID)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if existing == nil || existing.EventID != eventID {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}

	name := existing.Name
	email := existing.Email
	userID := existing.UserID
	title := existing.Title

	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	if req.Email != nil {
		email = textutils.NormalizeEmail(*req.Email)
	}
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t == "" {
			title = nil
		} else {
			title = &t
		}
	}

	err = s.inTx(ctx, func(txs *impl) error {
		if email != existing.Email {
			userID, _, err = txs.resolveGuestRequester(ctx, name, email)
			if err != nil {
				return err
			}
		}
		row, err := txs.store.GetEventRepo().UpdateSpeaker(ctx, repo.UpdateSpeakerParams{
			ID:        speakerID,
			UserID:    userID,
			Name:      name,
			Email:     email,
			Title:     title,
			UpdatedAt: nowUTC(),
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
					SetCustAppError(custerr.SetMessage("speaker email already exists for this event"))
			}
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if row == nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		out, err = txs.enrichSpeaker(ctx, row)
		return err
	})
	return out, err
}

func (s *impl) DeleteSpeaker(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	eventID, speakerID uuid.UUID,
) error {
	ev, err := s.requireEvent(ctx, eventID)
	if err != nil {
		return err
	}
	if err := s.authorize(principal, "event.write", &ev.OrgID); err != nil {
		return err
	}
	existing, err := s.store.GetEventRepo().GetSpeakerByID(ctx, speakerID)
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if existing == nil || existing.EventID != eventID {
		return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	return s.inTx(ctx, func(txs *impl) error {
		if err := txs.store.GetEventRepo().DeleteSpeaker(ctx, speakerID); err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		return nil
	})
}
