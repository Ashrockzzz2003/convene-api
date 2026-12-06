package approval

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// SubjectFields carries domain fields the policy may resolve org from.
type SubjectFields struct {
	OrgID         uuid.UUID
	VerticalOrgID *uuid.UUID
}

type StageAssigneeChoice struct {
	Stage  int32
	UserID uuid.UUID
}

type OpenCaseInput struct {
	PolicyKey       string
	SubjectType     string
	SubjectID       uuid.UUID
	ProposerUserID  uuid.UUID
	Fields          SubjectFields
	StageAssignees  []StageAssigneeChoice
	OptionalUserIDs []uuid.UUID
}

type DecisionResult struct {
	Case            *repo.Case
	Assignees       []repo.Assignee
	CaseStatus      string
	MandatoryDone   bool
	GatesStatusFlip bool // true when case moved to APPROVED or REJECTED via mandatory stage
	Rejected        bool
}

type Engine struct {
	repo repo.DataRepo
	cat  *Catalog
}

func NewEngine(r repo.DataRepo, cat *Catalog) *Engine {
	if cat == nil {
		cat = Global()
	}
	return &Engine{repo: r, cat: cat}
}

func (e *Engine) GetCase(ctx context.Context, subjectType string, subjectID uuid.UUID) (*repo.Case, error) {
	return e.repo.GetCaseBySubject(ctx, subjectType, subjectID)
}

func (e *Engine) OpenCase(ctx context.Context, in OpenCaseInput) (*repo.Case, []repo.Assignee, error) {
	if e.cat == nil {
		return nil, nil, fmt.Errorf("approval catalog not loaded")
	}
	policy, ok := e.cat.Policy(in.PolicyKey)
	if !ok {
		return nil, nil, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("unknown approval policy"))
	}
	if policy.SubjectType != in.SubjectType {
		return nil, nil, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("policy subject_type mismatch"))
	}

	existing, err := e.repo.GetCaseBySubject(ctx, in.SubjectType, in.SubjectID)
	if err != nil {
		return nil, nil, err
	}
	if existing != nil {
		assignees, err := e.repo.ListAssigneesByCaseID(ctx, existing.ID)
		return existing, assignees, err
	}

	now := time.Now().UTC()
	caseRow, err := e.repo.InsertCase(ctx, repo.InsertCaseParams{
		ID:             idutils.NewUUID(),
		SubjectType:    in.SubjectType,
		SubjectID:      in.SubjectID,
		PolicyKey:      in.PolicyKey,
		ProposerUserID: in.ProposerUserID,
		Status:         repo.CaseOpen,
		CreatedAt:      now,
		UpdatedAt:      now,
	})
	if err != nil {
		return nil, nil, err
	}

	chosen := map[int32]uuid.UUID{}
	for _, c := range in.StageAssignees {
		chosen[c.Stage] = c.UserID
	}

	for i, stage := range policy.Stages {
		stageIdx := int32(i)
		orgID, roleID, err := e.resolveStage(ctx, stage, in.Fields)
		if err != nil {
			return nil, nil, err
		}

		holds, err := e.repo.UserHoldsOrgRole(ctx, orgID, in.ProposerUserID, roleID)
		if err != nil {
			return nil, nil, err
		}
		if stage.SkipIfProposerHolds && holds {
			st := stageIdx
			oid, rid := orgID, roleID
			if _, err := e.repo.InsertAssignee(ctx, repo.InsertAssigneeParams{
				ID:        idutils.NewUUID(),
				CaseID:    caseRow.ID,
				Stage:     &st,
				Kind:      repo.KindMandatory,
				OrgID:     &oid,
				RoleID:    &rid,
				Required:  true,
				Skipped:   true,
				Status:    repo.StatusSkipped,
				DecidedAt: &now,
				CreatedAt: now,
			}); err != nil {
				return nil, nil, err
			}
			continue
		}

		var userID *uuid.UUID
		if uid, ok := chosen[stageIdx]; ok {
			okHold, err := e.repo.UserHoldsOrgRole(ctx, orgID, uid, roleID)
			if err != nil {
				return nil, nil, err
			}
			if !okHold {
				return nil, nil, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
					SetCustAppError(custerr.SetMessage(fmt.Sprintf("stage %d assignee does not hold required org role", stageIdx)))
			}
			userID = &uid
		}

		st := stageIdx
		oid, rid := orgID, roleID
		if _, err := e.repo.InsertAssignee(ctx, repo.InsertAssigneeParams{
			ID:        idutils.NewUUID(),
			CaseID:    caseRow.ID,
			Stage:     &st,
			Kind:      repo.KindMandatory,
			OrgID:     &oid,
			RoleID:    &rid,
			UserID:    userID,
			Required:  true,
			Skipped:   false,
			Status:    repo.StatusPending,
			CreatedAt: now,
		}); err != nil {
			return nil, nil, err
		}
	}

	if policy.Optional.Allowed {
		for _, uid := range in.OptionalUserIDs {
			u := uid
			if _, err := e.repo.InsertAssignee(ctx, repo.InsertAssigneeParams{
				ID:        idutils.NewUUID(),
				CaseID:    caseRow.ID,
				Kind:      repo.KindOptional,
				UserID:    &u,
				Required:  false,
				Skipped:   false,
				Status:    repo.StatusPending,
				CreatedAt: now,
			}); err != nil {
				return nil, nil, err
			}
		}
	}

	assignees, err := e.repo.ListAssigneesByCaseID(ctx, caseRow.ID)
	if err != nil {
		return nil, nil, err
	}

	// If all mandatory stages skipped at open, mark case approved.
	if mandatoryComplete(assignees) {
		caseRow, err = e.updateCaseStatus(ctx, caseRow, repo.CaseApproved, now)
		if err != nil {
			return nil, nil, err
		}
	}

	return caseRow, assignees, nil
}

func (e *Engine) AddOptional(ctx context.Context, subjectType string, subjectID uuid.UUID, userIDs []uuid.UUID) error {
	caseRow, err := e.repo.GetCaseBySubject(ctx, subjectType, subjectID)
	if err != nil {
		return err
	}
	if caseRow == nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("approval case not open yet; submit first"))
	}
	policy, ok := e.cat.Policy(caseRow.PolicyKey)
	if !ok || !policy.Optional.Allowed {
		return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("optional reviewers not allowed"))
	}
	now := time.Now().UTC()
	for _, uid := range userIDs {
		u := uid
		if _, err := e.repo.GetUserName(ctx, u); err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
				SetCustAppError(custerr.SetMessage("user not found"))
		}
		_, err := e.repo.InsertAssignee(ctx, repo.InsertAssigneeParams{
			ID:        idutils.NewUUID(),
			CaseID:    caseRow.ID,
			Kind:      repo.KindOptional,
			UserID:    &u,
			Required:  false,
			Status:    repo.StatusPending,
			CreatedAt: now,
		})
		if err != nil {
			// ignore unique violations at service layer
			return err
		}
	}
	return nil
}

func (e *Engine) RemoveOptional(ctx context.Context, subjectType string, subjectID, userID uuid.UUID) (int64, error) {
	caseRow, err := e.repo.GetCaseBySubject(ctx, subjectType, subjectID)
	if err != nil {
		return 0, err
	}
	if caseRow == nil {
		return 0, nil
	}
	return e.repo.DeleteOptionalAssigneePending(ctx, caseRow.ID, userID)
}

// DecisionInput is the actor context for RecordDecision.
type DecisionInput struct {
	ActorUserID uuid.UUID
	Approve     bool
	Reason      *string
	// OpenSlotEligible is true when the actor may fill the current open
	// (unassigned) mandatory slot via ACL (org role / general admin).
	OpenSlotEligible bool
	// PlatformOverride lets platform/general admins act on named mandatory
	// slots and, on approve, skip remaining mandatory stages so one decision
	// closes the case (global approval).
	PlatformOverride bool
	// OverrideBy labels who triggered a global override, e.g.
	// "platform administrator" or "general administrator".
	OverrideBy string
}

func (e *Engine) RecordDecision(
	ctx context.Context,
	subjectType string,
	subjectID uuid.UUID,
	in DecisionInput,
) (*DecisionResult, error) {
	caseRow, err := e.repo.GetCaseBySubject(ctx, subjectType, subjectID)
	if err != nil {
		return nil, err
	}
	if caseRow == nil || caseRow.Status != repo.CaseOpen {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("no open approval case"))
	}
	assignees, err := e.repo.ListAssigneesByCaseID(ctx, caseRow.ID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	decision := repo.StatusApproved
	if !in.Approve {
		decision = repo.StatusRejected
	}

	current := currentMandatoryStage(assignees)
	var target *repo.Assignee

	if current != nil {
		canAct, err := e.canActOnMandatory(ctx, current, in.ActorUserID, in.OpenSlotEligible, in.PlatformOverride)
		if err != nil {
			return nil, err
		}
		if canAct {
			target = current
		}
	}
	if target == nil {
		for i := range assignees {
			a := &assignees[i]
			if a.Kind == repo.KindOptional && a.Status == repo.StatusPending && a.UserID != nil && *a.UserID == in.ActorUserID {
				target = a
				break
			}
		}
	}
	if target == nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}

	uid := in.ActorUserID
	decisionReason := in.Reason
	if in.Approve && in.PlatformOverride && (decisionReason == nil || strings.TrimSpace(*decisionReason) == "") {
		by := strings.TrimSpace(in.OverrideBy)
		if by == "" {
			by = "platform administrator"
		}
		msg := "Global approval by " + by
		decisionReason = &msg
	}
	updated, err := e.repo.UpdateAssigneeDecision(ctx, target.ID, &uid, decision, decisionReason, &now, false)
	if err != nil {
		return nil, err
	}

	result := &DecisionResult{GatesStatusFlip: false}
	if target.Kind == repo.KindOptional {
		assignees, err = e.repo.ListAssigneesByCaseID(ctx, caseRow.ID)
		if err != nil {
			return nil, err
		}
		result.Case = caseRow
		result.Assignees = assignees
		return result, nil
	}

	if !in.Approve {
		caseRow, err = e.updateCaseStatus(ctx, caseRow, repo.CaseRejected, now)
		if err != nil {
			return nil, err
		}
		result.Case = caseRow
		result.CaseStatus = repo.CaseRejected
		result.GatesStatusFlip = true
		result.Rejected = true
		assignees, _ = e.repo.ListAssigneesByCaseID(ctx, caseRow.ID)
		result.Assignees = assignees
		return result, nil
	}

	_ = updated

	// Global approve: skip remaining pending mandatory stages.
	if in.PlatformOverride {
		assignees, err = e.repo.ListAssigneesByCaseID(ctx, caseRow.ID)
		if err != nil {
			return nil, err
		}
		by := strings.TrimSpace(in.OverrideBy)
		if by == "" {
			by = "platform administrator"
		}
		skipReason := "Global approval — stage skipped by " + by
		for i := range assignees {
			a := &assignees[i]
			if a.Kind != repo.KindMandatory || a.Status != repo.StatusPending || a.Skipped {
				continue
			}
			if a.ID == target.ID {
				continue
			}
			if _, err := e.repo.UpdateAssigneeDecision(ctx, a.ID, &uid, repo.StatusSkipped, &skipReason, &now, true); err != nil {
				return nil, err
			}
		}
	}

	assignees, err = e.repo.ListAssigneesByCaseID(ctx, caseRow.ID)
	if err != nil {
		return nil, err
	}

	if mandatoryComplete(assignees) {
		caseRow, err = e.updateCaseStatus(ctx, caseRow, repo.CaseApproved, now)
		if err != nil {
			return nil, err
		}
		result.Case = caseRow
		result.CaseStatus = repo.CaseApproved
		result.MandatoryDone = true
		result.GatesStatusFlip = true
		result.Assignees = assignees
		return result, nil
	}

	result.Case = caseRow
	result.Assignees = assignees
	return result, nil
}

func (e *Engine) CurrentMandatory(ctx context.Context, subjectType string, subjectID uuid.UUID) (*repo.Assignee, error) {
	caseRow, err := e.repo.GetCaseBySubject(ctx, subjectType, subjectID)
	if err != nil || caseRow == nil {
		return nil, err
	}
	assignees, err := e.repo.ListAssigneesByCaseID(ctx, caseRow.ID)
	if err != nil {
		return nil, err
	}
	return currentMandatoryStage(assignees), nil
}

func (e *Engine) CancelCase(ctx context.Context, subjectType string, subjectID uuid.UUID) error {
	caseRow, err := e.repo.GetCaseBySubject(ctx, subjectType, subjectID)
	if err != nil || caseRow == nil {
		return err
	}
	_, err = e.updateCaseStatus(ctx, caseRow, repo.CaseCancelled, time.Now().UTC())
	return err
}

// ReopenCase moves a REJECTED or APPROVED case back to OPEN and clears decided
// assignees so a resubmit, new upload, or post-approval reject can be reviewed.
// Skip-if-proposer rows stay skipped.
func (e *Engine) ReopenCase(ctx context.Context, subjectType string, subjectID uuid.UUID) error {
	caseRow, err := e.repo.GetCaseBySubject(ctx, subjectType, subjectID)
	if err != nil || caseRow == nil {
		return err
	}
	if caseRow.Status == repo.CaseOpen {
		return nil
	}
	if caseRow.Status != repo.CaseRejected && caseRow.Status != repo.CaseApproved {
		return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("approval case cannot be reopened"))
	}
	now := time.Now().UTC()
	if _, err := e.updateCaseStatus(ctx, caseRow, repo.CaseOpen, now); err != nil {
		return err
	}
	return e.repo.ResetDecidedAssignees(ctx, caseRow.ID)
}

// DropCase removes the approval case and its assignees so the next submit
// builds stages from the subject's current fields. No-op when there is no case.
func (e *Engine) DropCase(ctx context.Context, subjectType string, subjectID uuid.UUID) error {
	if err := e.repo.DeleteAssigneesBySubject(ctx, subjectType, subjectID); err != nil {
		return err
	}
	return e.repo.DeleteCaseBySubject(ctx, subjectType, subjectID)
}

// WithdrawCaseForEdit clears review progress after the subject is edited so it
// must go through approval again. OPEN cases only reset decisions; terminal
// cases (APPROVED / REJECTED / CANCELLED) move back to OPEN then reset.
// No-op when there is no case.
func (e *Engine) WithdrawCaseForEdit(ctx context.Context, subjectType string, subjectID uuid.UUID) error {
	caseRow, err := e.repo.GetCaseBySubject(ctx, subjectType, subjectID)
	if err != nil || caseRow == nil {
		return err
	}
	now := time.Now().UTC()
	switch caseRow.Status {
	case repo.CaseOpen:
		return e.repo.ResetDecidedAssignees(ctx, caseRow.ID)
	case repo.CaseApproved, repo.CaseRejected, repo.CaseCancelled:
		if _, err := e.updateCaseStatus(ctx, caseRow, repo.CaseOpen, now); err != nil {
			return err
		}
		return e.repo.ResetDecidedAssignees(ctx, caseRow.ID)
	default:
		return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("approval case cannot be withdrawn for edit"))
	}
}

// ResetOptionalDecisions clears optional reviewer chips after artwork changes
// while the case is still open. No-op when there is no open case.
func (e *Engine) ResetOptionalDecisions(ctx context.Context, subjectType string, subjectID uuid.UUID) error {
	caseRow, err := e.repo.GetCaseBySubject(ctx, subjectType, subjectID)
	if err != nil || caseRow == nil {
		return err
	}
	if caseRow.Status != repo.CaseOpen {
		return nil
	}
	return e.repo.ResetAssigneesByKind(ctx, caseRow.ID, repo.KindOptional)
}

func (e *Engine) updateCaseStatus(ctx context.Context, caseRow *repo.Case, status string, now time.Time) (*repo.Case, error) {
	updated, err := e.repo.UpdateCaseStatus(ctx, caseRow.ID, status, caseRow.Status, now)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, statusChangedError()
		}
		return nil, err
	}
	if updated == nil {
		return nil, statusChangedError()
	}
	return updated, nil
}

func statusChangedError() error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
		SetCustAppError(custerr.SetMessage("status changed concurrently"))
}

func (e *Engine) Enrich(ctx context.Context, subjectType string, subjectID uuid.UUID) ([]repo.Assignee, *repo.Case, error) {
	caseRow, err := e.repo.GetCaseBySubject(ctx, subjectType, subjectID)
	if err != nil {
		return nil, nil, err
	}
	if caseRow == nil {
		return nil, nil, nil
	}
	assignees, err := e.repo.ListAssigneesByCaseID(ctx, caseRow.ID)
	return assignees, caseRow, err
}

func (e *Engine) resolveStage(ctx context.Context, stage StageDef, fields SubjectFields) (uuid.UUID, uuid.UUID, error) {
	var orgID uuid.UUID
	switch {
	case stage.Org.Slug != "":
		org, err := e.repo.GetOrganizationBySlug(ctx, stage.Org.Slug)
		if err != nil {
			return uuid.Nil, uuid.Nil, err
		}
		if org == nil {
			return uuid.Nil, uuid.Nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
				SetCustAppError(custerr.SetMessage("approval org slug not found: " + stage.Org.Slug))
		}
		orgID = org.ID
	case stage.Org.FromSubject == OrgFromSubjectOrgID:
		orgID = fields.OrgID
	case stage.Org.FromSubject == OrgFromSubjectVerticalOrgID:
		if fields.VerticalOrgID == nil {
			return uuid.Nil, uuid.Nil, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage("vertical_org_id required for approval stage"))
		}
		orgID = *fields.VerticalOrgID
	default:
		return uuid.Nil, uuid.Nil, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("unsupported org.from_subject"))
	}

	role, err := e.repo.GetOrganizationRoleByName(ctx, stage.Role)
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	if role == nil {
		return uuid.Nil, uuid.Nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
			SetCustAppError(custerr.SetMessage("approval role not found: " + stage.Role))
	}
	return orgID, role.ID, nil
}

func (e *Engine) canActOnMandatory(
	ctx context.Context,
	a *repo.Assignee,
	actor uuid.UUID,
	openSlotEligible bool,
	platformOverride bool,
) (bool, error) {
	if a.Status != repo.StatusPending || a.Skipped {
		return false, nil
	}
	if platformOverride {
		return true, nil
	}
	if a.UserID != nil {
		return *a.UserID == actor, nil
	}
	if openSlotEligible {
		return true, nil
	}
	if a.OrgID == nil || a.RoleID == nil {
		return false, nil
	}
	return e.repo.UserHoldsOrgRole(ctx, *a.OrgID, actor, *a.RoleID)
}

func currentMandatoryStage(assignees []repo.Assignee) *repo.Assignee {
	var best *repo.Assignee
	for i := range assignees {
		a := &assignees[i]
		if a.Kind != repo.KindMandatory || a.Stage == nil {
			continue
		}
		if a.Status == repo.StatusPending && !a.Skipped {
			if best == nil || *a.Stage < *best.Stage {
				best = a
			}
		}
	}
	return best
}

func mandatoryComplete(assignees []repo.Assignee) bool {
	found := false
	for _, a := range assignees {
		if a.Kind != repo.KindMandatory {
			continue
		}
		found = true
		if a.Status != repo.StatusApproved && a.Status != repo.StatusSkipped {
			return false
		}
	}
	return found
}
