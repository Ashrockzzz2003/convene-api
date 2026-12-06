package aiaction

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	aiactionrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/aiaction"
	"github.com/IAmRiteshKoushik/convene-platform/internal/mcp"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/aiaction"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	convenemcp "github.com/IAmRiteshKoushik/convene-platform/mcp"
	"github.com/google/uuid"
)

const (
	defaultActionTTLMinutes = 15
	maxStoredResponseBytes  = 64 * 1024
)

var (
	catalogOnce sync.Once
	catalogList []mcp.Tool
	catalogErr  error
)

func (s *impl) catalogTools() ([]mcp.Tool, error) {
	if len(s.tools) > 0 {
		return s.tools, nil
	}
	catalogOnce.Do(func() {
		catalogList, catalogErr = mcp.Load(convenemcp.CatalogYAML)
	})
	return catalogList, catalogErr
}

func actionTTL() time.Duration {
	if raw := strings.TrimSpace(os.Getenv("MCP_ACTION_TTL_MINUTES")); raw != "" {
		if mins, err := strconv.Atoi(raw); err == nil && mins > 0 && mins <= 1440 {
			return time.Duration(mins) * time.Minute
		}
	}
	return defaultActionTTLMinutes * time.Minute
}

func requireContextLink() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("MCP_REQUIRE_CONTEXT_LINK")))
	return v == "true" || v == "1" || v == "yes"
}

func approvalURL(id uuid.UUID) string {
	path := "/ai-actions/" + id.String()
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("STUDIO_BASE_URL")), "/")
	if base == "" {
		return path
	}
	return base + path
}

func isAuditAdmin(principal authmodels.AuthenticatedPrincipal) bool {
	return principal.IsPlatformAdministrator || principal.IsGeneralAdmin
}

func effectiveStatus(status string, expiresAt, now time.Time) string {
	if status == models.StatusPending && !expiresAt.After(now) {
		return models.StatusExpired
	}
	return status
}

func toDTO(row aiactionrepo.Action, now time.Time) models.ActionDTO {
	q := row.RequestQuery
	if q == nil {
		q = map[string]string{}
	}
	return models.ActionDTO{
		ID:                   row.ID,
		ToolName:             row.ToolName,
		HTTPMethod:           row.HTTPMethod,
		RequestPath:          row.RequestPath,
		RequestQuery:         q,
		RequestBody:          row.RequestBody,
		BodySHA256:           row.BodySHA256,
		Destructive:          row.Destructive,
		Summary:              row.Summary,
		ContextLink:          row.ContextLink,
		Status:               effectiveStatus(row.Status, row.ExpiresAt, now),
		ApprovalURL:          approvalURL(row.ID),
		ProposerUserID:       row.ProposerUserID,
		ProposerEmail:        row.ProposerEmail,
		ProposerName:         row.ProposerName,
		DecidedByUserID:      row.DecidedByUserID,
		DecidedByEmail:       row.DecidedByEmail,
		DecidedByName:        row.DecidedByName,
		DecisionNote:         row.DecisionNote,
		DecidedAt:            row.DecidedAt,
		ExpiresAt:            row.ExpiresAt,
		ExecutedStatusCode:   row.ExecutedStatusCode,
		ExecutedResponseBody: row.ExecutedResponseBody,
		ExecutedAt:           row.ExecutedAt,
		CreatedAt:            row.CreatedAt,
	}
}

func canonicalBodyAndHash(raw json.RawMessage) (json.RawMessage, string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return nil, "", nil
	}
	var parsed any
	if err := json.Unmarshal(trimmed, &parsed); err != nil {
		return nil, "", fmt.Errorf("request_body must be valid JSON")
	}
	canonical, err := json.Marshal(parsed)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(canonical)
	return json.RawMessage(canonical), hex.EncodeToString(sum[:]), nil
}

func truncateResponse(raw []byte) string {
	if len(raw) <= maxStoredResponseBytes {
		return string(raw)
	}
	return string(raw[:maxStoredResponseBytes]) + "\n[truncated]"
}

func validJSONOrNil(raw []byte) json.RawMessage {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || !json.Valid(trimmed) {
		return nil
	}
	return append(json.RawMessage(nil), trimmed...)
}

func internalErr(err error) error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
		SetCustAppError(custerr.SetErr(err))
}

func invalidReqErr(msg string) error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
		SetCustAppError(custerr.SetMessage(msg))
}

func forbiddenErr(msg string) error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN).
		SetCustAppError(custerr.SetMessage(msg))
}

func notFoundErr(msg string) error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_NOT_EXIST).
		SetCustAppError(custerr.SetMessage(msg))
}

func conflictErr(msg string) error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_CONFLICT).
		SetCustAppError(custerr.SetMessage(msg))
}
