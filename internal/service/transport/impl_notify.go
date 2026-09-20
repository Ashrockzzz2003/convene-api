package transport

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/transport"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/transport"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

func (s *impl) ListNotifications(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
) (models.ListTransportNotificationsResponse, error) {
	resp := models.ListTransportNotificationsResponse{Notifications: []models.TransportNotificationDTO{}}
	existing, err := s.store.GetTransportRepo().GetRequestByID(ctx, id)
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if existing == nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if err := s.authorize(principal, "notify.read", &existing.OrgID); err != nil {
		return resp, err
	}
	rows, err := s.store.GetTransportRepo().ListNotificationsByRequestID(ctx, id)
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	out := make([]models.TransportNotificationDTO, 0, len(rows))
	for i := range rows {
		out = append(out, mapNotificationDTO(&rows[i]))
	}
	resp.Notifications = out
	return resp, nil
}

func (s *impl) CreateNotification(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	req *models.CreateTransportNotificationRequest,
) (models.TransportNotificationDTO, error) {
	var out models.TransportNotificationDTO
	existing, err := s.store.GetTransportRepo().GetRequestByID(ctx, id)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if existing == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if err := s.authorize(principal, "transport.notify", &existing.OrgID); err != nil {
		return out, err
	}
	row, err := s.store.GetTransportRepo().InsertNotification(ctx, repo.InsertNotificationParams{
		ID:        idutils.NewUUID(),
		RequestID: id,
		Audience:  strings.ToUpper(strings.TrimSpace(req.Audience)),
		Subject:   req.Subject,
		Message:   req.Message,
		Extras:    req.Extras,
		SentBy:    principal.UserID,
		SentAt:    nowUTC(),
	})
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	return mapNotificationDTO(row), nil
}

func mapNotificationDTO(row *repo.TransportNotification) models.TransportNotificationDTO {
	meta := row.Extras
	if len(meta) == 0 {
		meta = nil
	}
	return models.TransportNotificationDTO{
		ID:        row.ID,
		RequestID: row.RequestID,
		Audience:  row.Audience,
		Subject:   row.Subject,
		Message:   row.Message,
		Extras:    json.RawMessage(meta),
		SentBy:    row.SentBy,
		SentAt:    row.SentAt,
	}
}
