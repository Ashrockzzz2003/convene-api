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

func (s *impl) ListRegistrations(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	eventID uuid.UUID,
) (models.ListRegistrationsResponse, error) {
	resp := models.ListRegistrationsResponse{Registrations: []models.RegistrationDTO{}}
	ev, err := s.requireEvent(ctx, eventID)
	if err != nil {
		return resp, err
	}
	if err := s.authorize(principal, "event.read", &ev.OrgID); err != nil {
		return resp, err
	}
	rows, err := s.store.GetEventRepo().ListRegistrationsByEventID(ctx, eventID)
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	out := make([]models.RegistrationDTO, 0, len(rows))
	for i := range rows {
		out = append(out, mapRegistrationDTO(&rows[i]))
	}
	resp.Registrations = out
	return resp, nil
}

func (s *impl) CreateRegistration(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	eventID uuid.UUID,
	req *models.CreateRegistrationRequest,
) (models.RegistrationDTO, error) {
	var out models.RegistrationDTO
	ev, err := s.requireEvent(ctx, eventID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "event.write", &ev.OrgID); err != nil {
		return out, err
	}
	var org *string
	if req.Organization != nil {
		o := strings.TrimSpace(*req.Organization)
		if o != "" {
			org = &o
		}
	}
	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetEventRepo().InsertRegistration(ctx, repo.InsertRegistrationParams{
			ID:           idutils.NewUUID(),
			EventID:      eventID,
			Name:         strings.TrimSpace(req.Name),
			Email:        textutils.NormalizeEmail(req.Email),
			Organization: org,
			CreatedAt:    nowUTC(),
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
					SetCustAppError(custerr.SetMessage("registration email already exists for this event"))
			}
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out = mapRegistrationDTO(row)
		return nil
	})
	return out, err
}
