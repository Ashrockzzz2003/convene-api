package approvalrepo

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	SubjectPoster      = "POSTER"
	SubjectProcurement = "PROCUREMENT"
	SubjectBill        = "BILL"

	CaseOpen      = "OPEN"
	CaseApproved  = "APPROVED"
	CaseRejected  = "REJECTED"
	CaseCancelled = "CANCELLED"

	KindMandatory = "MANDATORY"
	KindOptional  = "OPTIONAL"

	StatusPending  = "PENDING"
	StatusApproved = "APPROVED"
	StatusRejected = "REJECTED"
	StatusSkipped  = "SKIPPED"
)

type Case struct {
	ID             uuid.UUID
	SubjectType    string
	SubjectID      uuid.UUID
	PolicyKey      string
	ProposerUserID uuid.UUID
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Assignee struct {
	ID        uuid.UUID
	CaseID    uuid.UUID
	Stage     *int32
	Kind      string
	OrgID     *uuid.UUID
	RoleID    *uuid.UUID
	UserID    *uuid.UUID
	Required  bool
	Skipped   bool
	Status    string
	Reason    *string
	DecidedAt *time.Time
	CreatedAt time.Time
	OrgSlug   *string
	RoleName  *string
	UserName  *string
	UserEmail *string
}

type InsertCaseParams struct {
	ID             uuid.UUID
	SubjectType    string
	SubjectID      uuid.UUID
	PolicyKey      string
	ProposerUserID uuid.UUID
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type InsertAssigneeParams struct {
	ID        uuid.UUID
	CaseID    uuid.UUID
	Stage     *int32
	Kind      string
	OrgID     *uuid.UUID
	RoleID    *uuid.UUID
	UserID    *uuid.UUID
	Required  bool
	Skipped   bool
	Status    string
	Reason    *string
	DecidedAt *time.Time
	CreatedAt time.Time
}

type Org struct {
	ID   uuid.UUID
	Name string
	Slug string
}

type Role struct {
	ID   uuid.UUID
	Name string
}

type DataRepo interface {
	InsertCase(ctx context.Context, p InsertCaseParams) (*Case, error)
	GetCaseBySubject(ctx context.Context, subjectType string, subjectID uuid.UUID) (*Case, error)
	UpdateCaseStatus(ctx context.Context, caseID uuid.UUID, status, fromStatus string, now time.Time) (*Case, error)

	InsertAssignee(ctx context.Context, p InsertAssigneeParams) (*Assignee, error)
	ListAssigneesByCaseID(ctx context.Context, caseID uuid.UUID) ([]Assignee, error)
	UpdateAssigneeDecision(ctx context.Context, id uuid.UUID, userID *uuid.UUID, status string, reason *string, decidedAt *time.Time, skipped bool) (*Assignee, error)
	DeleteOptionalAssigneePending(ctx context.Context, caseID, userID uuid.UUID) (int64, error)
	DeleteAssigneesBySubject(ctx context.Context, subjectType string, subjectID uuid.UUID) error
	DeleteCaseBySubject(ctx context.Context, subjectType string, subjectID uuid.UUID) error
	ResetDecidedAssignees(ctx context.Context, caseID uuid.UUID) error
	ResetAssigneesByKind(ctx context.Context, caseID uuid.UUID, kind string) error

	GetOrganizationBySlug(ctx context.Context, slug string) (*Org, error)
	GetOrganizationByID(ctx context.Context, id uuid.UUID) (*Org, error)
	GetOrganizationRoleByName(ctx context.Context, name string) (*Role, error)
	UserHoldsOrgRole(ctx context.Context, orgID, userID, roleID uuid.UUID) (bool, error)
	GetUserName(ctx context.Context, userID uuid.UUID) (string, error)
}
