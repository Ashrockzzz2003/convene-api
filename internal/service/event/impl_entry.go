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

func (s *impl) ListEntries(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	eventID uuid.UUID,
) (models.ListEntriesResponse, error) {
	resp := models.ListEntriesResponse{Entries: []models.EntryDTO{}}
	ev, err := s.requireEvent(ctx, eventID)
	if err != nil {
		return resp, err
	}
	if err := s.authorize(principal, "event.entry.write", &ev.OrgID); err != nil {
		return resp, err
	}
	rows, err := s.store.GetEventRepo().ListEntriesByEventID(ctx, eventID)
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	out := make([]models.EntryDTO, 0, len(rows))
	for i := range rows {
		out = append(out, mapEntryDTO(&rows[i]))
	}
	resp.Entries = out
	return resp, nil
}

func (s *impl) CreateEntries(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	eventID uuid.UUID,
	req *models.CreateEntryRequest,
) (models.ListEntriesResponse, error) {
	resp := models.ListEntriesResponse{Entries: []models.EntryDTO{}}
	ev, err := s.requireEvent(ctx, eventID)
	if err != nil {
		return resp, err
	}
	if err := s.authorize(principal, "event.entry.write", &ev.OrgID); err != nil {
		return resp, err
	}

	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		switch req.Kind {
		case models.EntryKindRegistered:
			out := make([]models.EntryDTO, 0, len(req.RegistrationIDs))
			for _, regID := range req.RegistrationIDs {
				reg, err := txs.store.GetEventRepo().GetRegistrationByID(ctx, regID)
				if err != nil {
					return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
						SetCustAppError(custerr.SetErr(err))
				}
				if reg == nil || reg.EventID != eventID {
					return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
						SetCustAppError(custerr.SetMessage("registration does not belong to this event"))
				}
				rid := reg.ID
				email := reg.Email
				row, err := txs.store.GetEventRepo().InsertEntry(ctx, repo.InsertEntryParams{
					ID:             idutils.NewUUID(),
					EventID:        eventID,
					Kind:           models.EntryKindRegistered,
					RegistrationID: &rid,
					AttendeeName:   reg.Name,
					Email:          &email,
					Organization:   reg.Organization,
					GateNote:       req.GateNote,
					EnteredBy:      principal.UserID,
					EnteredAt:      now,
				})
				if err != nil {
					var pgErr *pgconn.PgError
					if errors.As(err, &pgErr) && pgErr.Code == "23505" {
						return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
							SetCustAppError(custerr.SetMessage("registration already has a gate entry"))
					}
					return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
						SetCustAppError(custerr.SetErr(err))
				}
				out = append(out, mapEntryDTO(row))
			}
			resp.Entries = out
			return nil

		case models.EntryKindAdHoc:
			var email *string
			if req.Email != nil {
				e := textutils.NormalizeEmail(*req.Email)
				if e != "" {
					email = &e
				}
			}
			var org *string
			if req.Organization != nil {
				o := strings.TrimSpace(*req.Organization)
				if o != "" {
					org = &o
				}
			}
			row, err := txs.store.GetEventRepo().InsertEntry(ctx, repo.InsertEntryParams{
				ID:           idutils.NewUUID(),
				EventID:      eventID,
				Kind:         models.EntryKindAdHoc,
				AttendeeName: strings.TrimSpace(req.AttendeeName),
				Email:        email,
				Organization: org,
				GateNote:     req.GateNote,
				EnteredBy:    principal.UserID,
				EnteredAt:    now,
			})
			if err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
					SetCustAppError(custerr.SetErr(err))
			}
			resp.Entries = []models.EntryDTO{mapEntryDTO(row)}
			return nil
		}

		return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("kind must be REGISTERED or AD_HOC"))
	})
	return resp, err
}

func (s *impl) UpdateEntry(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	eventID, entryID uuid.UUID,
	req *models.UpdateEntryRequest,
) (models.EntryDTO, error) {
	var out models.EntryDTO
	ev, err := s.requireEvent(ctx, eventID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "event.entry.write", &ev.OrgID); err != nil {
		return out, err
	}
	existing, err := s.store.GetEventRepo().GetEntryByID(ctx, entryID)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if existing == nil || existing.EventID != eventID {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}

	name := existing.AttendeeName
	email := existing.Email
	org := existing.Organization
	gateNote := existing.GateNote

	if req.AttendeeName != nil {
		name = strings.TrimSpace(*req.AttendeeName)
	}
	if req.Email != nil {
		e := textutils.NormalizeEmail(*req.Email)
		if e == "" {
			email = nil
		} else {
			email = &e
		}
	}
	if req.Organization != nil {
		o := strings.TrimSpace(*req.Organization)
		if o == "" {
			org = nil
		} else {
			org = &o
		}
	}
	if req.GateNote != nil {
		g := strings.TrimSpace(*req.GateNote)
		if g == "" {
			gateNote = nil
		} else {
			gateNote = &g
		}
	}

	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetEventRepo().UpdateEntry(ctx, repo.UpdateEntryParams{
			ID:           entryID,
			AttendeeName: name,
			Email:        email,
			Organization: org,
			GateNote:     gateNote,
			UpdatedAt:    nowUTC(),
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if row == nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		out = mapEntryDTO(row)
		return nil
	})
	return out, err
}

func (s *impl) DeleteEntry(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	eventID, entryID uuid.UUID,
) error {
	ev, err := s.requireEvent(ctx, eventID)
	if err != nil {
		return err
	}
	if err := s.authorize(principal, "event.entry.write", &ev.OrgID); err != nil {
		return err
	}
	existing, err := s.store.GetEventRepo().GetEntryByID(ctx, entryID)
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if existing == nil || existing.EventID != eventID {
		return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	return s.inTx(ctx, func(txs *impl) error {
		if err := txs.store.GetEventRepo().DeleteEntry(ctx, entryID); err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		return nil
	})
}
