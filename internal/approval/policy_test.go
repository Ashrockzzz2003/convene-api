package approval

import (
	"testing"

	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
)

func TestLoadPolicies(t *testing.T) {
	cat, err := Load("../../config/approval/policies.yaml")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	p, ok := cat.Policy(PolicyPosterDefault)
	if !ok {
		t.Fatal("missing poster_default")
	}
	if p.SubjectType != "POSTER" || len(p.Stages) != 1 {
		t.Fatalf("unexpected poster policy: %+v", p)
	}
	proc, ok := cat.Policy(PolicyProcurementDefault)
	if !ok || len(proc.Stages) != 2 {
		t.Fatalf("unexpected procurement policy: %+v", proc)
	}
	if !proc.Stages[1].SkipIfProposerHolds {
		t.Fatal("vertical stage should skip_if_proposer_holds")
	}
}

func TestMandatoryCompleteAndCurrentStage(t *testing.T) {
	s0, s1 := int32(0), int32(1)
	assignees := []repo.Assignee{
		{Kind: repo.KindMandatory, Stage: &s0, Status: repo.StatusApproved},
		{Kind: repo.KindMandatory, Stage: &s1, Status: repo.StatusPending},
		{Kind: repo.KindOptional, Status: repo.StatusApproved},
	}
	if mandatoryComplete(assignees) {
		t.Fatal("should not be complete while stage 1 pending")
	}
	cur := currentMandatoryStage(assignees)
	if cur == nil || *cur.Stage != 1 {
		t.Fatalf("expected current stage 1, got %+v", cur)
	}

	assignees[1].Status = repo.StatusSkipped
	if !mandatoryComplete(assignees) {
		t.Fatal("skipped counts as complete")
	}
}
