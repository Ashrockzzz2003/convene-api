package aiaction

import (
	"context"
	"fmt"

	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/aiaction"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/google/uuid"
)

func (s *impl) Reject(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	req models.DecisionRequest,
) (models.ActionDTO, error) {
	if err := req.Validate(); err != nil {
		return models.ActionDTO{}, invalidReqErr(err.Error())
	}
	now := s.now()
	existing, err := s.getRepo().GetByID(ctx, id)
	if err != nil {
		return models.ActionDTO{}, internalErr(err)
	}
	if existing == nil {
		return models.ActionDTO{}, notFoundErr("ai action not found")
	}
	if existing.ProposerUserID != principal.UserID && !isAuditAdmin(principal) {
		return models.ActionDTO{}, forbiddenErr("cannot reject another user's ai action")
	}
	eff := effectiveStatus(existing.Status, existing.ExpiresAt, now)
	if eff != models.StatusPending {
		return models.ActionDTO{}, conflictErr(fmt.Sprintf("ai action cannot be rejected in status %s", eff))
	}
	ok, err := s.getRepo().Reject(ctx, id, principal.UserID, req.Note, now)
	if err != nil {
		return models.ActionDTO{}, internalErr(err)
	}
	if !ok {
		return models.ActionDTO{}, conflictErr("ai action is no longer pending")
	}
	updated, err := s.getRepo().GetByID(ctx, id)
	if err != nil {
		return models.ActionDTO{}, internalErr(err)
	}
	if updated == nil {
		return models.ActionDTO{}, notFoundErr("ai action not found")
	}
	return toDTO(*updated, now), nil
}
