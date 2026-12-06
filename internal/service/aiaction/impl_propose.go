package aiaction

import (
	"context"
	"strings"

	aiactionrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/aiaction"
	"github.com/IAmRiteshKoushik/convene-platform/internal/mcp"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/aiaction"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/google/uuid"
)

func (s *impl) Propose(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req models.ProposeRequest,
	headerContextLink string,
) (models.ActionDTO, error) {
	if err := req.Validate(); err != nil {
		return models.ActionDTO{}, invalidReqErr(err.Error())
	}
	if req.ContextLink == "" {
		req.ContextLink = strings.TrimSpace(headerContextLink)
		if err := models.ValidateContextLink(req.ContextLink); err != nil {
			return models.ActionDTO{}, invalidReqErr(err.Error())
		}
	}
	if requireContextLink() && req.ContextLink == "" {
		return models.ActionDTO{}, invalidReqErr("context_link is required")
	}

	tools, err := s.catalogTools()
	if err != nil {
		return models.ActionDTO{}, internalErr(err)
	}
	tool, err := mcp.FindWriteTool(tools, req.ToolName, req.HTTPMethod, req.RequestPath)
	if err != nil {
		if mcp.IsForbiddenWritePath(req.RequestPath) {
			return models.ActionDTO{}, forbiddenErr(err.Error())
		}
		return models.ActionDTO{}, invalidReqErr(err.Error())
	}

	body, bodyHash, err := canonicalBodyAndHash(req.RequestBody)
	if err != nil {
		return models.ActionDTO{}, invalidReqErr(err.Error())
	}
	if !tool.AcceptsBody() && len(body) > 0 {
		return models.ActionDTO{}, invalidReqErr("this write tool does not accept a request_body")
	}

	query := map[string]string{}
	for k, v := range req.RequestQuery {
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k != "" && v != "" {
			query[k] = v
		}
	}

	now := s.now()
	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}
	row := aiactionrepo.Action{
		ID:             id,
		ToolName:       tool.Name,
		HTTPMethod:     tool.Method,
		RequestPath:    req.RequestPath,
		RequestQuery:   query,
		RequestBody:    body,
		BodySHA256:     bodyHash,
		Destructive:    tool.IsDestructive(),
		Summary:        req.Summary,
		ContextLink:    req.ContextLink,
		Status:         models.StatusPending,
		ProposerUserID: principal.UserID,
		ProposerEmail:  principal.Email,
		ExpiresAt:      now.Add(actionTTL()),
		CreatedAt:      now,
	}
	if err := s.getRepo().Create(ctx, row); err != nil {
		return models.ActionDTO{}, internalErr(err)
	}
	if loaded, err := s.getRepo().GetByID(ctx, id); err == nil && loaded != nil {
		return toDTO(*loaded, now), nil
	}
	return toDTO(row, now), nil
}
