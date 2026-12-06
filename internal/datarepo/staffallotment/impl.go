package staffallotmentrepo

import (
	"context"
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
	return &repoImpl{dbtx: dbtx, log: log.Named(literals.RepoStaffAllotment)}
}

func (r *repoImpl) GetOrgMemberByOrgAndUser(ctx context.Context, orgID, userID uuid.UUID) (*OrgMember, error) {
	q := dbqueries.New()
	row, err := q.GetOrgMemberByOrgIDAndUserID(ctx, r.dbtx, &dbqueries.GetOrgMemberByOrgIDAndUserIDParams{
		OrgID:  orgID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapOrgMember(row), nil
}

func (r *repoImpl) ListOrgMembersByUser(ctx context.Context, userID uuid.UUID) ([]OrgMember, error) {
	q := dbqueries.New()
	rows, err := q.ListOrgMemberIDsByUserID(ctx, r.dbtx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]OrgMember, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapOrgMember(row))
	}
	return out, nil
}

func (r *repoImpl) Insert(ctx context.Context, p InsertParams) (*StaffAllotment, error) {
	q := dbqueries.New()
	row, err := q.InsertStaffAllotment(ctx, r.dbtx, &dbqueries.InsertStaffAllotmentParams{
		ID:          p.ID,
		OrgID:       p.OrgID,
		OrgMemberID: p.OrgMemberID,
		TargetType:  p.TargetType,
		TargetID:    p.TargetID,
		VenueID:     uuidPtr(p.VenueID),
		Title:       p.Title,
		Description: textPtr(p.Description),
		Status:      p.Status,
		StartAt:     timePtr(p.StartAt),
		EndAt:       timePtr(p.EndAt),
		CreatedAt:   textutils.ToPgtime(p.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapAllotment(row), nil
}

func (r *repoImpl) GetByID(ctx context.Context, id uuid.UUID) (*StaffAllotment, error) {
	q := dbqueries.New()
	row, err := q.GetStaffAllotmentByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapAllotment(row), nil
}

func (r *repoImpl) ListByTarget(ctx context.Context, targetType string, targetID uuid.UUID) ([]StaffAllotment, error) {
	q := dbqueries.New()
	rows, err := q.ListStaffAllotmentsByTarget(ctx, r.dbtx, &dbqueries.ListStaffAllotmentsByTargetParams{
		TargetType: targetType,
		TargetID:   targetID,
	})
	if err != nil {
		return nil, err
	}
	return mapAllotmentList(rows), nil
}

func (r *repoImpl) Update(ctx context.Context, p UpdateParams) (*StaffAllotment, error) {
	q := dbqueries.New()
	row, err := q.UpdateStaffAllotment(ctx, r.dbtx, &dbqueries.UpdateStaffAllotmentParams{
		ID:          p.ID,
		OrgMemberID: p.OrgMemberID,
		VenueID:     uuidPtr(p.VenueID),
		Title:       p.Title,
		Description: textPtr(p.Description),
		Status:      p.Status,
		StartAt:     timePtr(p.StartAt),
		EndAt:       timePtr(p.EndAt),
		UpdatedAt:   textutils.ToPgtime(p.UpdatedAt),
		FromStatus:  p.FromStatus,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapAllotment(row), nil
}

func (r *repoImpl) Delete(ctx context.Context, id uuid.UUID) error {
	q := dbqueries.New()
	return q.DeleteStaffAllotment(ctx, r.dbtx, id)
}

func (r *repoImpl) ListByOrgID(ctx context.Context, orgID uuid.UUID) ([]StaffAllotment, error) {
	q := dbqueries.New()
	rows, err := q.ListStaffAllotmentsByOrgID(ctx, r.dbtx, orgID)
	if err != nil {
		return nil, err
	}
	return mapAllotmentList(rows), nil
}

func (r *repoImpl) ListByVenueID(ctx context.Context, venueID uuid.UUID) ([]StaffAllotment, error) {
	q := dbqueries.New()
	rows, err := q.ListStaffAllotmentsByVenueID(ctx, r.dbtx, uuidPtr(&venueID))
	if err != nil {
		return nil, err
	}
	return mapAllotmentList(rows), nil
}

func (r *repoImpl) ListByOrgMemberIDs(ctx context.Context, memberIDs []uuid.UUID) ([]StaffAllotment, error) {
	if len(memberIDs) == 0 {
		return []StaffAllotment{}, nil
	}
	q := dbqueries.New()
	rows, err := q.ListStaffAllotmentsByOrgMemberIDs(ctx, r.dbtx, memberIDs)
	if err != nil {
		return nil, err
	}
	return mapAllotmentList(rows), nil
}

func mapAllotmentList(rows []*dbqueries.StaffAllotment) []StaffAllotment {
	out := make([]StaffAllotment, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapAllotment(row))
	}
	return out
}

func mapAllotment(row *dbqueries.StaffAllotment) *StaffAllotment {
	if row == nil {
		return nil
	}
	return &StaffAllotment{
		ID:          row.ID,
		OrgID:       row.OrgID,
		OrgMemberID: row.OrgMemberID,
		TargetType:  row.TargetType,
		TargetID:    row.TargetID,
		VenueID:     fromPgUUID(row.VenueID),
		Title:       row.Title,
		Description: fromPgText(row.Description),
		Status:      row.Status,
		StartAt:     fromPgTime(row.StartAt),
		EndAt:       fromPgTime(row.EndAt),
		CreatedAt:   fromPgTimeVal(row.CreatedAt),
		UpdatedAt:   fromPgTimeVal(row.UpdatedAt),
	}
}

func mapOrgMember(row *dbqueries.OrgMember) *OrgMember {
	return &OrgMember{
		ID:     row.ID,
		OrgID:  row.OrgID,
		UserID: row.UserID,
		State:  row.State,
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

func uuidPtr(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func fromPgUUID(u pgtype.UUID) *uuid.UUID {
	if !u.Valid {
		return nil
	}
	id := uuid.UUID(u.Bytes)
	return &id
}

func timePtr(t *time.Time) pgtype.Timestamp {
	if t == nil {
		return pgtype.Timestamp{}
	}
	return textutils.ToPgtime(*t)
}

func fromPgTime(t pgtype.Timestamp) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func fromPgTimeVal(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}
