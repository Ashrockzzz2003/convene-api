package aiaction

import (
	"context"

	aiactionrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/aiaction"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/aiaction"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/google/uuid"
)

func (s *impl) List(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	q models.ListQuery,
) (models.ListActionsResponse, error) {
	now := s.now()
	var proposerID *uuid.UUID
	if q.Mine || !isAuditAdmin(principal) {
		id := principal.UserID
		proposerID = &id
	}
	rows, err := s.getRepo().List(ctx, aiactionrepo.ListFilter{
		ProposerUserID: proposerID,
		ToolName:       q.ToolName,
		Status:         q.Status,
		Now:            now,
		Limit:          q.Limit,
		Offset:         q.Offset,
	})
	if err != nil {
		return models.ListActionsResponse{}, internalErr(err)
	}
	out := make([]models.ActionDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDTO(row, now))
	}
	return models.ListActionsResponse{Actions: out}, nil
}

func (s *impl) Get(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
) (models.ActionDTO, error) {
	row, err := s.getRepo().GetByID(ctx, id)
	if err != nil {
		return models.ActionDTO{}, internalErr(err)
	}
	if row == nil {
		return models.ActionDTO{}, notFoundErr("ai action not found")
	}
	if row.ProposerUserID != principal.UserID && !isAuditAdmin(principal) {
		return models.ActionDTO{}, forbiddenErr("cannot access another user's ai action")
	}
	return toDTO(*row, s.now()), nil
}
