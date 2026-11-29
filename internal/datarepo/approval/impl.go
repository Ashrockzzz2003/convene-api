package approvalrepo

import (
	"context"
	"errors"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type repoImpl struct {
	dbtx dbqueries.DBTX
	log  *logger.Logger
}

func NewRepo(dbtx dbqueries.DBTX, log *logger.Logger) DataRepo {
	return &repoImpl{dbtx: dbtx, log: log.Named(literals.RepoApproval)}
}

func (r *repoImpl) InsertCase(ctx context.Context, p InsertCaseParams) (*Case, error) {
	q := dbqueries.New()
	row, err := q.InsertApprovalCase(ctx, r.dbtx, &dbqueries.InsertApprovalCaseParams{
		ID:             p.ID,
		SubjectType:    p.SubjectType,
		SubjectID:      p.SubjectID,
		PolicyKey:      p.PolicyKey,
		ProposerUserID: p.ProposerUserID,
		Status:         p.Status,
		CreatedAt:      timeVal(p.CreatedAt),
		UpdatedAt:      timeVal(p.UpdatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapCase(row), nil
}

func (r *repoImpl) GetCaseBySubject(ctx context.Context, subjectType string, subjectID uuid.UUID) (*Case, error) {
	q := dbqueries.New()
	row, err := q.GetApprovalCaseBySubject(ctx, r.dbtx, &dbqueries.GetApprovalCaseBySubjectParams{
		SubjectType: subjectType,
		SubjectID:   subjectID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapCase(row), nil
}

func (r *repoImpl) UpdateCaseStatus(ctx context.Context, caseID uuid.UUID, status, fromStatus string, now time.Time) (*Case, error) {
	q := dbqueries.New()
	row, err := q.UpdateApprovalCaseStatus(ctx, r.dbtx, &dbqueries.UpdateApprovalCaseStatusParams{
		ID:         caseID,
		Status:     status,
		UpdatedAt:  timeVal(now),
		FromStatus: fromStatus,
	})
	if err != nil {
		return nil, err
	}
	return mapCase(row), nil
}

func (r *repoImpl) InsertAssignee(ctx context.Context, p InsertAssigneeParams) (*Assignee, error) {
	q := dbqueries.New()
	row, err := q.InsertApprovalAssignee(ctx, r.dbtx, &dbqueries.InsertApprovalAssigneeParams{
		ID:        p.ID,
		CaseID:    p.CaseID,
		Stage:     int4Ptr(p.Stage),
		Kind:      p.Kind,
		OrgID:     uuidPtr(p.OrgID),
		RoleID:    uuidPtr(p.RoleID),
		UserID:    uuidPtr(p.UserID),
		Required:  p.Required,
		Skipped:   p.Skipped,
		Status:    p.Status,
		Reason:    textPtr(p.Reason),
		DecidedAt: timePtr(p.DecidedAt),
		CreatedAt: timeVal(p.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapAssigneeRow(row), nil
}

func (r *repoImpl) ListAssigneesByCaseID(ctx context.Context, caseID uuid.UUID) ([]Assignee, error) {
	q := dbqueries.New()
	rows, err := q.ListApprovalAssigneesByCaseID(ctx, r.dbtx, caseID)
	if err != nil {
		return nil, err
	}
	out := make([]Assignee, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapAssigneeList(row))
	}
	return out, nil
}

func (r *repoImpl) UpdateAssigneeDecision(
	ctx context.Context,
	id uuid.UUID,
	userID *uuid.UUID,
	status string,
	reason *string,
	decidedAt *time.Time,
	skipped bool,
) (*Assignee, error) {
	q := dbqueries.New()
	row, err := q.UpdateApprovalAssigneeDecision(ctx, r.dbtx, &dbqueries.UpdateApprovalAssigneeDecisionParams{
		ID:        id,
		UserID:    uuidPtr(userID),
		Status:    status,
		Reason:    textPtr(reason),
		DecidedAt: timePtr(decidedAt),
		Skipped:   skipped,
	})
	if err != nil {
		return nil, err
	}
	return mapAssigneeRow(row), nil
}

func (r *repoImpl) DeleteOptionalAssigneePending(ctx context.Context, caseID, userID uuid.UUID) (int64, error) {
	q := dbqueries.New()
	return q.DeleteApprovalOptionalAssigneePending(ctx, r.dbtx, &dbqueries.DeleteApprovalOptionalAssigneePendingParams{
		CaseID: caseID,
		UserID: uuidPtr(&userID),
	})
}

func (r *repoImpl) DeleteAssigneesBySubject(ctx context.Context, subjectType string, subjectID uuid.UUID) error {
	q := dbqueries.New()
	return q.DeleteApprovalAssigneesBySubject(ctx, r.dbtx, &dbqueries.DeleteApprovalAssigneesBySubjectParams{
		SubjectType: subjectType,
		SubjectID:   subjectID,
	})
}

func (r *repoImpl) DeleteCaseBySubject(ctx context.Context, subjectType string, subjectID uuid.UUID) error {
	q := dbqueries.New()
	return q.DeleteApprovalCaseBySubject(ctx, r.dbtx, &dbqueries.DeleteApprovalCaseBySubjectParams{
		SubjectType: subjectType,
		SubjectID:   subjectID,
	})
}

func (r *repoImpl) ResetDecidedAssignees(ctx context.Context, caseID uuid.UUID) error {
	q := dbqueries.New()
	return q.ResetApprovalDecidedAssignees(ctx, r.dbtx, caseID)
}

func (r *repoImpl) ResetAssigneesByKind(ctx context.Context, caseID uuid.UUID, kind string) error {
	q := dbqueries.New()
	return q.ResetApprovalAssigneesByKind(ctx, r.dbtx, &dbqueries.ResetApprovalAssigneesByKindParams{
		CaseID: caseID,
		Kind:   kind,
	})
}

func (r *repoImpl) GetOrganizationBySlug(ctx context.Context, slug string) (*Org, error) {
	q := dbqueries.New()
	row, err := q.GetOrganizationBySlug(ctx, r.dbtx, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &Org{ID: row.ID, Name: row.Name, Slug: row.Slug}, nil
}

func (r *repoImpl) GetOrganizationByID(ctx context.Context, id uuid.UUID) (*Org, error) {
	q := dbqueries.New()
	row, err := q.GetOrganizationByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &Org{ID: row.ID, Name: row.Name, Slug: row.Slug}, nil
}

func (r *repoImpl) GetOrganizationRoleByName(ctx context.Context, name string) (*Role, error) {
	q := dbqueries.New()
	row, err := q.GetOrganizationRoleByName(ctx, r.dbtx, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &Role{ID: row.ID, Name: row.Name}, nil
}

func (r *repoImpl) UserHoldsOrgRole(ctx context.Context, orgID, userID, roleID uuid.UUID) (bool, error) {
	q := dbqueries.New()
	return q.UserHoldsOrgRole(ctx, r.dbtx, &dbqueries.UserHoldsOrgRoleParams{
		OrgID:  orgID,
		UserID: userID,
		RoleID: roleID,
	})
}

func (r *repoImpl) GetUserName(ctx context.Context, userID uuid.UUID) (string, error) {
	q := dbqueries.New()
	row, err := q.GetUserNameByID(ctx, r.dbtx, userID)
	if err != nil {
		return "", err
	}
	return row.Name, nil
}

func mapCase(row *dbqueries.ApprovalCase) *Case {
	return &Case{
		ID:             row.ID,
		SubjectType:    row.SubjectType,
		SubjectID:      row.SubjectID,
		PolicyKey:      row.PolicyKey,
		ProposerUserID: row.ProposerUserID,
		Status:         row.Status,
		CreatedAt:      fromPgTime(row.CreatedAt),
		UpdatedAt:      fromPgTime(row.UpdatedAt),
	}
}

func mapAssigneeRow(row *dbqueries.ApprovalAssignee) *Assignee {
	return &Assignee{
		ID:        row.ID,
		CaseID:    row.CaseID,
		Stage:     fromPgInt4(row.Stage),
		Kind:      row.Kind,
		OrgID:     fromPgUUID(row.OrgID),
		RoleID:    fromPgUUID(row.RoleID),
		UserID:    fromPgUUID(row.UserID),
		Required:  row.Required,
		Skipped:   row.Skipped,
		Status:    row.Status,
		Reason:    fromPgText(row.Reason),
		DecidedAt: fromPgTimePtr(row.DecidedAt),
		CreatedAt: fromPgTime(row.CreatedAt),
	}
}

func mapAssigneeList(row *dbqueries.ListApprovalAssigneesByCaseIDRow) Assignee {
	return Assignee{
		ID:        row.ID,
		CaseID:    row.CaseID,
		Stage:     fromPgInt4(row.Stage),
		Kind:      row.Kind,
		OrgID:     fromPgUUID(row.OrgID),
		RoleID:    fromPgUUID(row.RoleID),
		UserID:    fromPgUUID(row.UserID),
		Required:  row.Required,
		Skipped:   row.Skipped,
		Status:    row.Status,
		Reason:    fromPgText(row.Reason),
		DecidedAt: fromPgTimePtr(row.DecidedAt),
		CreatedAt: fromPgTime(row.CreatedAt),
		OrgSlug:   fromPgText(row.OrgSlug),
		RoleName:  fromPgText(row.RoleName),
		UserName:  fromPgText(row.UserName),
		UserEmail: fromPgText(row.UserEmail),
	}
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

func timeVal(t time.Time) pgtype.Timestamp {
	return pgtype.Timestamp{Time: t.UTC(), Valid: true}
}

func timePtr(t *time.Time) pgtype.Timestamp {
	if t == nil {
		return pgtype.Timestamp{}
	}
	return pgtype.Timestamp{Time: t.UTC(), Valid: true}
}

func fromPgTime(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}

func fromPgTimePtr(t pgtype.Timestamp) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func int4Ptr(n *int32) pgtype.Int4 {
	if n == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *n, Valid: true}
}

func fromPgInt4(n pgtype.Int4) *int32 {
	if !n.Valid {
		return nil
	}
	v := n.Int32
	return &v
}
