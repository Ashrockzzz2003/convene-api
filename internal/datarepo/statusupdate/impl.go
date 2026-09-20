package statusupdaterepo

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type repoImpl struct {
	dbtx dbqueries.DBTX
	log  *logger.Logger
}

func NewRepo(dbtx dbqueries.DBTX, log *logger.Logger) DataRepo {
	return &repoImpl{dbtx: dbtx, log: log.Named(literals.RepoStatusUpdate)}
}

func (r *repoImpl) Insert(ctx context.Context, p InsertParams) (*StatusUpdate, error) {
	q := dbqueries.New()
	row, err := q.InsertStatusUpdate(ctx, r.dbtx, &dbqueries.InsertStatusUpdateParams{
		ID:           p.ID,
		OrgID:        p.OrgID,
		TargetType:   p.TargetType,
		TargetID:     p.TargetID,
		Title:        textPtr(p.Title),
		Message:      p.Message,
		Category:     p.Category,
		Severity:     p.Severity,
		Source:       p.Source,
		AuthorUserID: p.AuthorUserID,
		Meta:         metaBytes(p.Meta),
		CreatedAt:    textutils.ToPgtime(p.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapRow(row), nil
}

func (r *repoImpl) GetByID(ctx context.Context, id uuid.UUID) (*StatusUpdate, error) {
	q := dbqueries.New()
	row, err := q.GetStatusUpdateByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapRow(row), nil
}

func (r *repoImpl) Update(ctx context.Context, p UpdateParams) (*StatusUpdate, error) {
	q := dbqueries.New()
	row, err := q.UpdateStatusUpdate(ctx, r.dbtx, &dbqueries.UpdateStatusUpdateParams{
		ID:        p.ID,
		Title:     textPtr(p.Title),
		Message:   p.Message,
		Category:  p.Category,
		Severity:  p.Severity,
		Meta:      metaBytes(p.Meta),
		UpdatedAt: textutils.ToPgtime(p.UpdatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapRow(row), nil
}

func (r *repoImpl) Delete(ctx context.Context, id uuid.UUID) error {
	q := dbqueries.New()
	return q.DeleteStatusUpdate(ctx, r.dbtx, id)
}

func (r *repoImpl) ListByTarget(ctx context.Context, targetType string, targetID uuid.UUID) ([]StatusUpdate, error) {
	q := dbqueries.New()
	rows, err := q.ListStatusUpdatesByTarget(ctx, r.dbtx, &dbqueries.ListStatusUpdatesByTargetParams{
		TargetType: targetType,
		TargetID:   targetID,
	})
	if err != nil {
		return nil, err
	}
	return mapList(rows), nil
}

func (r *repoImpl) ListByOrgID(ctx context.Context, orgID uuid.UUID) ([]StatusUpdate, error) {
	q := dbqueries.New()
	rows, err := q.ListStatusUpdatesByOrgID(ctx, r.dbtx, orgID)
	if err != nil {
		return nil, err
	}
	return mapList(rows), nil
}

func mapList(rows []*dbqueries.StatusUpdate) []StatusUpdate {
	out := make([]StatusUpdate, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapRow(row))
	}
	return out
}

func mapRow(row *dbqueries.StatusUpdate) *StatusUpdate {
	if row == nil {
		return nil
	}
	return &StatusUpdate{
		ID:           row.ID,
		OrgID:        row.OrgID,
		TargetType:   row.TargetType,
		TargetID:     row.TargetID,
		Title:        fromPgText(row.Title),
		Message:      row.Message,
		Category:     row.Category,
		Severity:     row.Severity,
		Source:       row.Source,
		AuthorUserID: row.AuthorUserID,
		Meta:         json.RawMessage(row.Meta),
		CreatedAt:    fromPgTimeVal(row.CreatedAt),
		UpdatedAt:    fromPgTimeVal(row.UpdatedAt),
	}
}

func textPtr(s *string) pgtype.Text {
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

func metaBytes(m json.RawMessage) []byte {
	if len(m) == 0 || string(m) == "null" {
		return nil
	}
	return []byte(m)
}

func fromPgTimeVal(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}
