package aiactionrepo

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/rustfs"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type repoImpl struct {
	dbtx   dbqueries.DBTX
	rustfs *rustfs.Client
	log    *logger.Logger
}

func NewRepo(dbtx dbqueries.DBTX, rustfsClient *rustfs.Client, log *logger.Logger) DataRepo {
	return &repoImpl{dbtx: dbtx, rustfs: rustfsClient, log: log.Named(literals.RepoAIAction)}
}

func (r *repoImpl) Create(ctx context.Context, action Action) error {
	rawQuery, err := encodeQuery(action.RequestQuery)
	if err != nil {
		return err
	}
	var rawBody []byte
	if len(action.RequestBody) > 0 && string(action.RequestBody) != "null" {
		rawBody = append([]byte(nil), action.RequestBody...)
	}
	return dbqueries.New().InsertAIAction(ctx, r.dbtx, &dbqueries.InsertAIActionParams{
		ID:             action.ID,
		ToolName:       action.ToolName,
		HttpMethod:     action.HTTPMethod,
		RequestPath:    action.RequestPath,
		RequestQuery:   rawQuery,
		RequestBody:    rawBody,
		BodySha256:     action.BodySHA256,
		Destructive:    action.Destructive,
		Summary:        action.Summary,
		ContextLink:    action.ContextLink,
		Status:         action.Status,
		ProposerUserID: action.ProposerUserID,
		ExpiresAt:      textutils.ToPgtime(action.ExpiresAt),
		CreatedAt:      textutils.ToPgtime(action.CreatedAt),
	})
}

func (r *repoImpl) GetByID(ctx context.Context, id uuid.UUID) (*Action, error) {
	row, err := dbqueries.New().GetAIActionByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if row == nil {
		return nil, nil
	}
	act, err := mapDetailRow(
		row.ID, row.ToolName, row.HttpMethod, row.RequestPath,
		row.RequestQuery, row.RequestBody, row.BodySha256, row.Destructive,
		row.Summary, row.ContextLink, row.Status,
		row.ProposerUserID, row.ProposerEmail, row.ProposerName,
		row.DecidedByUserID, row.DecidedByEmail, row.DecidedByName,
		row.DecisionNote, row.DecidedAt, row.ExpiresAt,
		row.ExecutedStatusCode, row.ExecutedResponseBody, row.ExecutedAt, row.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &act, nil
}

func (r *repoImpl) List(ctx context.Context, filter ListFilter) ([]Action, error) {
	rows, err := dbqueries.New().ListAIActions(ctx, r.dbtx, &dbqueries.ListAIActionsParams{
		ProposerUserID: optionalUUIDPtr(filter.ProposerUserID),
		ToolName:       optionalText(filter.ToolName),
		Status:         optionalText(filter.Status),
		NowTs:          textutils.ToPgtime(filter.Now),
		OffsetRows:     filter.Offset,
		LimitRows:      filter.Limit,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Action, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		act, err := mapDetailRow(
			row.ID, row.ToolName, row.HttpMethod, row.RequestPath,
			row.RequestQuery, row.RequestBody, row.BodySha256, row.Destructive,
			row.Summary, row.ContextLink, row.Status,
			row.ProposerUserID, row.ProposerEmail, row.ProposerName,
			row.DecidedByUserID, row.DecidedByEmail, row.DecidedByName,
			row.DecisionNote, row.DecidedAt, row.ExpiresAt,
			row.ExecutedStatusCode, row.ExecutedResponseBody, row.ExecutedAt, row.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		out = append(out, act)
	}
	return out, nil
}

func (r *repoImpl) ClaimForExecution(
	ctx context.Context,
	id, proposerUserID, decidedByUserID uuid.UUID,
	note *string,
	now time.Time,
) (*Action, error) {
	row, err := dbqueries.New().ClaimAIActionForExecution(ctx, r.dbtx, &dbqueries.ClaimAIActionForExecutionParams{
		DecidedByUserID: pgUUID(decidedByUserID),
		DecisionNote:    optionalTextPtr(note),
		DecidedAt:       textutils.ToPgtime(now),
		ID:              id,
		ProposerUserID:  proposerUserID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if row == nil {
		return nil, nil
	}
	act, err := mapDetailRow(
		row.ID, row.ToolName, row.HttpMethod, row.RequestPath,
		row.RequestQuery, row.RequestBody, row.BodySha256, row.Destructive,
		row.Summary, row.ContextLink, row.Status,
		row.ProposerUserID, "", "",
		row.DecidedByUserID, pgtype.Text{}, pgtype.Text{},
		row.DecisionNote, row.DecidedAt, row.ExpiresAt,
		row.ExecutedStatusCode, row.ExecutedResponseBody, row.ExecutedAt, row.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &act, nil
}

func (r *repoImpl) CompleteExecution(
	ctx context.Context,
	id uuid.UUID,
	status string,
	statusCode int,
	responseBody string,
	executedAt time.Time,
) (bool, error) {
	n, err := dbqueries.New().CompleteAIActionExecution(ctx, r.dbtx, &dbqueries.CompleteAIActionExecutionParams{
		Status:               status,
		ExecutedStatusCode:   pgtype.Int4{Int32: int32(statusCode), Valid: true},
		ExecutedResponseBody: pgtype.Text{String: responseBody, Valid: true},
		ExecutedAt:           textutils.ToPgtime(executedAt),
		ID:                   id,
	})
	return n > 0, err
}

func (r *repoImpl) Reject(ctx context.Context, id, decidedByUserID uuid.UUID, note *string, now time.Time) (bool, error) {
	n, err := dbqueries.New().RejectAIAction(ctx, r.dbtx, &dbqueries.RejectAIActionParams{
		DecidedByUserID: pgUUID(decidedByUserID),
		DecisionNote:    optionalTextPtr(note),
		DecidedAt:       textutils.ToPgtime(now),
		ID:              id,
	})
	return n > 0, err
}

func (r *repoImpl) Cancel(ctx context.Context, id, proposerUserID, decidedByUserID uuid.UUID, note *string, now time.Time) (bool, error) {
	n, err := dbqueries.New().CancelAIAction(ctx, r.dbtx, &dbqueries.CancelAIActionParams{
		DecidedByUserID: pgUUID(decidedByUserID),
		DecisionNote:    optionalTextPtr(note),
		DecidedAt:       textutils.ToPgtime(now),
		ID:              id,
		ProposerUserID:  proposerUserID,
	})
	return n > 0, err
}

func mapDetailRow(
	id uuid.UUID,
	toolName, httpMethod, requestPath string,
	requestQuery json.RawMessage,
	requestBody []byte,
	bodySha256 string,
	destructive bool,
	summary, contextLink, status string,
	proposerUserID uuid.UUID,
	proposerEmail, proposerName string,
	decidedByUserID pgtype.UUID,
	decidedByEmail, decidedByName, decisionNote pgtype.Text,
	decidedAt, expiresAt pgtype.Timestamp,
	executedStatusCode pgtype.Int4,
	executedResponseBody pgtype.Text,
	executedAt, createdAt pgtype.Timestamp,
) (Action, error) {
	queryMap, err := decodeQuery(requestQuery)
	if err != nil {
		return Action{}, err
	}
	var body json.RawMessage
	if len(requestBody) > 0 {
		body = append(json.RawMessage(nil), requestBody...)
	}
	return Action{
		ID:                   id,
		ToolName:             toolName,
		HTTPMethod:           httpMethod,
		RequestPath:          requestPath,
		RequestQuery:         queryMap,
		RequestBody:          body,
		BodySHA256:           bodySha256,
		Destructive:          destructive,
		Summary:              summary,
		ContextLink:          contextLink,
		Status:               status,
		ProposerUserID:       proposerUserID,
		ProposerEmail:        proposerEmail,
		ProposerName:         proposerName,
		DecidedByUserID:      fromPgUUID(decidedByUserID),
		DecidedByEmail:       fromPgText(decidedByEmail),
		DecidedByName:        fromPgText(decidedByName),
		DecisionNote:         fromPgText(decisionNote),
		DecidedAt:            fromPgTimePtr(decidedAt),
		ExpiresAt:            fromPgTime(expiresAt),
		ExecutedStatusCode:   fromPgInt4(executedStatusCode),
		ExecutedResponseBody: fromPgText(executedResponseBody),
		ExecutedAt:           fromPgTimePtr(executedAt),
		CreatedAt:            fromPgTime(createdAt),
	}, nil
}

func encodeQuery(m map[string]string) (json.RawMessage, error) {
	if len(m) == 0 {
		return json.RawMessage(`{}`), nil
	}
	return json.Marshal(m)
}

func decodeQuery(raw json.RawMessage) (map[string]string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return map[string]string{}, nil
	}
	var out map[string]string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if out == nil {
		return map[string]string{}, nil
	}
	return out, nil
}

func pgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func optionalUUIDPtr(id *uuid.UUID) pgtype.UUID {
	if id == nil || *id == uuid.Nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func fromPgUUID(v pgtype.UUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}
	id := uuid.UUID(v.Bytes)
	return &id
}

func optionalText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func optionalTextPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func fromPgText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

func fromPgInt4(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int32)
	return &n
}

func fromPgTime(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time.UTC()
}

func fromPgTimePtr(t pgtype.Timestamp) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time.UTC()
	return &v
}
