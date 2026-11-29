package aiaction

import (
	"context"
	"fmt"
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/mcp"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/aiaction"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/google/uuid"
)

func (s *impl) Approve(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	sessionCookieToken string,
	req models.DecisionRequest,
) (models.ApproveResponse, error) {
	if err := req.Validate(); err != nil {
		return models.ApproveResponse{}, invalidReqErr(err.Error())
	}
	if sessionCookieToken == "" {
		return models.ApproveResponse{}, forbiddenErr("human approval requires a browser session cookie")
	}

	now := s.now()
	existing, err := s.getRepo().GetByID(ctx, id)
	if err != nil {
		return models.ApproveResponse{}, internalErr(err)
	}
	if existing == nil {
		return models.ApproveResponse{}, notFoundErr("ai action not found")
	}
	if existing.ProposerUserID != principal.UserID {
		return models.ApproveResponse{}, forbiddenErr("only the user who initiated this AI action can approve it")
	}
	eff := effectiveStatus(existing.Status, existing.ExpiresAt, now)
	if eff != models.StatusPending {
		return models.ApproveResponse{}, conflictErr(fmt.Sprintf("ai action cannot be approved in status %s", eff))
	}

	tools, err := s.catalogTools()
	if err != nil {
		return models.ApproveResponse{}, internalErr(err)
	}
	if _, err := mcp.FindWriteTool(tools, existing.ToolName, existing.HTTPMethod, existing.RequestPath); err != nil {
		return models.ApproveResponse{}, forbiddenErr(err.Error())
	}

	execFn := s.getExecutor()
	if execFn == nil {
		return models.ApproveResponse{}, internalErr(fmt.Errorf("ai action executor is not configured"))
	}

	claimed, err := s.getRepo().ClaimForExecution(ctx, id, principal.UserID, principal.UserID, req.Note, now)
	if err != nil {
		return models.ApproveResponse{}, internalErr(err)
	}
	if claimed == nil {
		return models.ApproveResponse{}, conflictErr("ai action is no longer pending")
	}

	statusCode, respBody, execErr := execFn(ctx, ExecRequest{
		ActionID:           claimed.ID,
		Method:             claimed.HTTPMethod,
		Path:               claimed.RequestPath,
		Query:              claimed.RequestQuery,
		Body:               claimed.RequestBody,
		SessionCookieToken: sessionCookieToken,
	})

	finalStatus := models.StatusExecuted
	storedBody := truncateResponse(respBody)
	if execErr != nil {
		finalStatus = models.StatusFailed
		if statusCode == 0 {
			statusCode = http.StatusInternalServerError
		}
		if storedBody == "" {
			storedBody = execErr.Error()
		}
	} else if statusCode < 200 || statusCode >= 300 {
		finalStatus = models.StatusFailed
	}

	executedAt := s.now()
	if _, err := s.getRepo().CompleteExecution(ctx, claimed.ID, finalStatus, statusCode, storedBody, executedAt); err != nil {
		return models.ApproveResponse{}, internalErr(err)
	}

	updated, err := s.getRepo().GetByID(ctx, claimed.ID)
	if err != nil {
		return models.ApproveResponse{}, internalErr(err)
	}
	if updated == nil {
		claimed.Status = finalStatus
		claimed.ExecutedStatusCode = &statusCode
		claimed.ExecutedResponseBody = &storedBody
		claimed.ExecutedAt = &executedAt
		updated = claimed
	}

	return models.ApproveResponse{
		Action:           toDTO(*updated, executedAt),
		DownstreamStatus: statusCode,
		DownstreamBody:   validJSONOrNil(respBody),
	}, nil
}
