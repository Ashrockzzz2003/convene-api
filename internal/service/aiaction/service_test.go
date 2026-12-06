package aiaction

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	aiactionrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/aiaction"
	"github.com/IAmRiteshKoushik/convene-platform/internal/mcp"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/aiaction"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type fakeRepo struct {
	mu      sync.Mutex
	actions map[uuid.UUID]aiactionrepo.Action
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{actions: map[uuid.UUID]aiactionrepo.Action{}}
}

func (f *fakeRepo) Create(_ context.Context, action aiactionrepo.Action) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.actions[action.ID] = action
	return nil
}

func (f *fakeRepo) GetByID(_ context.Context, id uuid.UUID) (*aiactionrepo.Action, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	a, ok := f.actions[id]
	if !ok {
		return nil, nil
	}
	cp := a
	return &cp, nil
}

func (f *fakeRepo) List(_ context.Context, filter aiactionrepo.ListFilter) ([]aiactionrepo.Action, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []aiactionrepo.Action{}
	for _, a := range f.actions {
		if filter.ProposerUserID != nil && a.ProposerUserID != *filter.ProposerUserID {
			continue
		}
		if filter.ToolName != "" && a.ToolName != filter.ToolName {
			continue
		}
		if filter.Status != "" && effectiveStatus(a.Status, a.ExpiresAt, filter.Now) != filter.Status {
			continue
		}
		out = append(out, a)
	}
	return out, nil
}

func (f *fakeRepo) ClaimForExecution(_ context.Context, id, proposerUserID, decidedByUserID uuid.UUID, note *string, now time.Time) (*aiactionrepo.Action, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	a, ok := f.actions[id]
	if !ok || a.ProposerUserID != proposerUserID || a.Status != models.StatusPending || !a.ExpiresAt.After(now) {
		return nil, nil
	}
	a.Status = models.StatusExecuting
	a.DecidedByUserID = &decidedByUserID
	a.DecisionNote = note
	a.DecidedAt = &now
	f.actions[id] = a
	cp := a
	return &cp, nil
}

func (f *fakeRepo) CompleteExecution(_ context.Context, id uuid.UUID, status string, statusCode int, responseBody string, executedAt time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	a, ok := f.actions[id]
	if !ok || a.Status != models.StatusExecuting {
		return false, nil
	}
	a.Status = status
	a.ExecutedStatusCode = &statusCode
	a.ExecutedResponseBody = &responseBody
	a.ExecutedAt = &executedAt
	f.actions[id] = a
	return true, nil
}

func (f *fakeRepo) Reject(_ context.Context, id, decidedByUserID uuid.UUID, note *string, now time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	a, ok := f.actions[id]
	if !ok || a.Status != models.StatusPending || !a.ExpiresAt.After(now) {
		return false, nil
	}
	a.Status = models.StatusRejected
	a.DecidedByUserID = &decidedByUserID
	a.DecisionNote = note
	a.DecidedAt = &now
	f.actions[id] = a
	return true, nil
}

func (f *fakeRepo) InsertUpload(_ context.Context, _ aiactionrepo.Upload) (*aiactionrepo.Upload, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeRepo) UpdateUploadObject(_ context.Context, _ uuid.UUID, _ string, _ int64, _ time.Time) (*aiactionrepo.Upload, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeRepo) GetUploadByID(_ context.Context, _ uuid.UUID) (*aiactionrepo.Upload, error) {
	return nil, nil
}

func (f *fakeRepo) GetUploadByUploaderThreadName(_ context.Context, _ uuid.UUID, _, _ string) (*aiactionrepo.Upload, error) {
	return nil, nil
}

func (f *fakeRepo) ListUploadsByUploaderAndThread(_ context.Context, _ uuid.UUID, _ string) ([]aiactionrepo.Upload, error) {
	return nil, nil
}

func (f *fakeRepo) UploadObject(_ context.Context, _, _ string, _ io.Reader) error {
	return errors.New("not implemented")
}

func (f *fakeRepo) PresignDownload(_ context.Context, _ string) (string, time.Time, error) {
	return "", time.Time{}, errors.New("not implemented")
}

func (f *fakeRepo) Cancel(_ context.Context, id, proposerUserID, decidedByUserID uuid.UUID, note *string, now time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	a, ok := f.actions[id]
	if !ok || a.ProposerUserID != proposerUserID || a.Status != models.StatusPending || !a.ExpiresAt.After(now) {
		return false, nil
	}
	a.Status = models.StatusCancelled
	a.DecidedByUserID = &decidedByUserID
	a.DecisionNote = note
	a.DecidedAt = &now
	f.actions[id] = a
	return true, nil
}

func testTools(t *testing.T) []mcp.Tool {
	t.Helper()
	tools, err := mcp.Load([]byte(`
tools:
  - name: create_venue
    method: POST
    path: /venue
    description: Create venue
  - name: cancel_procurement
    method: POST
    path: /procurement/{id}/cancel
    has_body: false
    destructive: true
    description: Cancel procurement
`))
	if err != nil {
		t.Fatal(err)
	}
	return tools
}

func errKind(err error) custerr.ErrorKind {
	var appErr custerr.AppError
	if errors.As(err, &appErr) {
		return appErr.Kind
	}
	return ""
}

func TestHITLProposeApproveAndAuditLog(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	baseNow := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	current := baseNow
	var execCount atomic.Int32
	var gotExec ExecRequest

	srv := NewServiceForTest(repo, func(_ context.Context, req ExecRequest) (int, []byte, error) {
		execCount.Add(1)
		gotExec = req
		return http.StatusCreated, []byte(`{"data":{"id":"venue-1"},"error":null}`), nil
	}, testTools(t), func() time.Time { return current }, nil)

	alice := authmodels.AuthenticatedPrincipal{UserID: uuid.New(), Email: "alice@example.com"}
	admin := authmodels.AuthenticatedPrincipal{UserID: uuid.New(), Email: "admin@example.com", IsPlatformAdministrator: true}

	// 1. Forbidden writes (registrations & accommodations) are rejected.
	if _, err := srv.Propose(context.Background(), alice, models.ProposeRequest{
		ToolName:    "sync_registrations",
		HTTPMethod:  "POST",
		RequestPath: "/users/sync",
		Summary:     "Sync ACM",
	}, ""); errKind(err) != custerr.ERR_KIND_FORBIDDEN {
		t.Fatalf("expected forbidden for /users/sync, got %v", err)
	}
	if _, err := srv.Propose(context.Background(), alice, models.ProposeRequest{
		ToolName:    "create_pool",
		HTTPMethod:  "POST",
		RequestPath: "/accommodation/pool",
		Summary:     "Create stay pool",
	}, ""); errKind(err) != custerr.ERR_KIND_FORBIDDEN {
		t.Fatalf("expected forbidden for /accommodation/pool, got %v", err)
	}

	// 2. Allowed write creates PENDING action with context_link and body hash.
	act, err := srv.Propose(context.Background(), alice, models.ProposeRequest{
		ToolName:    "create_venue",
		HTTPMethod:  "POST",
		RequestPath: "/venue",
		RequestBody: json.RawMessage(`{"name":"Auditorium"}`),
		Summary:     "Create Auditorium venue",
		ContextLink: "https://aistudio.google.com/app/prompts/xyz",
	}, "")
	if err != nil {
		t.Fatalf("propose failed: %v", err)
	}
	if act.Status != models.StatusPending || act.ContextLink != "https://aistudio.google.com/app/prompts/xyz" || act.BodySHA256 == "" {
		t.Fatalf("unexpected proposed action: %+v", act)
	}
	if execCount.Load() != 0 {
		t.Fatal("propose must never execute the target mutation")
	}

	// 3. Another user (even platform admin) cannot approve Alice's action.
	if _, err := srv.Approve(context.Background(), admin, act.ID, "admin-cookie", models.DecisionRequest{}); errKind(err) != custerr.ERR_KIND_FORBIDDEN {
		t.Fatalf("expected forbidden when non-proposer approves, got %v", err)
	}

	// 4. Empty cookie token is rejected.
	if _, err := srv.Approve(context.Background(), alice, act.ID, "", models.DecisionRequest{}); errKind(err) != custerr.ERR_KIND_FORBIDDEN {
		t.Fatalf("expected forbidden without cookie token, got %v", err)
	}

	// 5. Concurrent double-approve executes strictly once.
	var wg sync.WaitGroup
	var okCount, conflictCount atomic.Int32
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := srv.Approve(context.Background(), alice, act.ID, "alice-cookie", models.DecisionRequest{})
			if err == nil && res.Action.Status == models.StatusExecuted {
				okCount.Add(1)
			} else if errKind(err) == custerr.ERR_KIND_CONFLICT {
				conflictCount.Add(1)
			} else {
				t.Errorf("unexpected approve outcome: res=%+v err=%v", res, err)
			}
		}()
	}
	wg.Wait()
	if okCount.Load() != 1 || conflictCount.Load() != 1 || execCount.Load() != 1 {
		t.Fatalf("ok=%d conflict=%d exec=%d", okCount.Load(), conflictCount.Load(), execCount.Load())
	}
	if gotExec.SessionCookieToken != "alice-cookie" || gotExec.Method != "POST" || gotExec.Path != "/venue" {
		t.Fatalf("unexpected exec request: %+v", gotExec)
	}

	// 6. Audit log retains context_link & execution result; admin sees all, alice sees hers.
	adminList, err := srv.List(context.Background(), admin, models.ListQuery{Limit: 50})
	if err != nil || len(adminList.Actions) != 1 {
		t.Fatalf("admin list: %+v err=%v", adminList, err)
	}
	saved := adminList.Actions[0]
	if saved.Status != models.StatusExecuted || saved.ContextLink != "https://aistudio.google.com/app/prompts/xyz" || saved.ExecutedStatusCode == nil || *saved.ExecutedStatusCode != http.StatusCreated {
		t.Fatalf("audit row missing fields: %+v", saved)
	}

	// 7. DELETE proposals are rejected (UI-only).
	if _, err := srv.Propose(context.Background(), alice, models.ProposeRequest{
		ToolName:    "delete_venue",
		HTTPMethod:  "DELETE",
		RequestPath: "/venue/123",
		Summary:     "Delete temp venue",
	}, ""); errKind(err) != custerr.ERR_KIND_INVALID_REQUEST {
		t.Fatalf("expected invalid request for DELETE, got %v", err)
	}

	// 8. Expired action cannot be approved.
	expAct, err := srv.Propose(context.Background(), alice, models.ProposeRequest{
		ToolName:    "cancel_procurement",
		HTTPMethod:  "POST",
		RequestPath: "/procurement/123/cancel",
		Summary:     "Cancel draft procurement",
	}, "")
	if err != nil || !expAct.Destructive {
		t.Fatalf("cancel propose: %+v err=%v", expAct, err)
	}
	current = baseNow.Add(20 * time.Minute)
	if _, err := srv.Approve(context.Background(), alice, expAct.ID, "alice-cookie", models.DecisionRequest{}); errKind(err) != custerr.ERR_KIND_CONFLICT {
		t.Fatalf("expected conflict for expired action, got %v", err)
	}
}

func TestSetRouterResetsChiRouteContext(t *testing.T) {
	root := chi.NewRouter()
	venueRouter := chi.NewRouter()
	venueRouter.Post("/", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("convene_session"); err != nil || c.Value != "human-cookie" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"data":{"ok":true}}`))
	})
	root.Mount("/api/v1/venue", venueRouter)

	SetRouter(root, "/api/v1")
	defer SetExecutor(nil)

	// Simulate being called from inside an outer chi route handler.
	outerCtx := chi.NewRouteContext()
	outerCtx.RoutePath = "/approve"
	ctx := context.WithValue(context.Background(), chi.RouteCtxKey, outerCtx)

	code, body, err := getGlobalExecutor()(ctx, ExecRequest{
		ActionID:           uuid.New(),
		Method:             http.MethodPost,
		Path:               "/venue",
		Body:               []byte(`{"name":"Hall"}`),
		SessionCookieToken: "human-cookie",
	})
	if err != nil {
		t.Fatal(err)
	}
	if code != http.StatusCreated || string(body) != `{"data":{"ok":true}}` {
		t.Fatalf("code=%d body=%s", code, string(body))
	}
}
