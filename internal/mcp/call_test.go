package mcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCallForwardsBearerAndQuery(t *testing.T) {
	t.Parallel()

	var gotAuth, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotQuery = r.URL.Query().Get("status")
		if r.Method != http.MethodGet {
			t.Errorf("method %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":{"ok":true}}`)
	}))
	t.Cleanup(srv.Close)

	client, err := NewClient(srv.URL, "session-token")
	if err != nil {
		t.Fatal(err)
	}
	tool := Tool{
		Name:       "list_registrations",
		Method:     "GET",
		Path:       "/users/registrations",
		PathParams: nil,
		Query:      []string{"status"},
	}
	text, isError := Call(context.Background(), client, tool, json.RawMessage(`{"query":{"status":"pending"}}`))
	if isError {
		t.Fatal(text)
	}
	if gotAuth != "Bearer session-token" {
		t.Fatalf("auth %q", gotAuth)
	}
	if gotQuery != "pending" {
		t.Fatalf("query %q", gotQuery)
	}
	if !strings.Contains(text, "HTTP 200") || !strings.Contains(text, `"ok":true`) {
		t.Fatalf("text %s", text)
	}
}

func TestCallRejectsBodyOnReadOnly(t *testing.T) {
	t.Parallel()

	client, err := NewClient("http://example.test", "session-token")
	if err != nil {
		t.Fatal(err)
	}
	text, isError := Call(context.Background(), client, Tool{Name: "whoami", Method: "GET", Path: "/auth/me"}, json.RawMessage(`{"body":{"x":1}}`))
	if !isError || !strings.Contains(text, "read-only") {
		t.Fatalf("text=%s isError=%v", text, isError)
	}
}

func TestCallWriteOnlyProposesNeverCallsTarget(t *testing.T) {
	t.Parallel()

	var gotPath, gotMethod, gotContextHeader string
	var gotPayload proposePayload
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotContextHeader = r.Header.Get("X-Convene-Context-Link")
		if r.URL.Path == "/venue" {
			t.Errorf("write tool must NEVER call target route /venue directly")
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotPayload)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"data":{"id":"0198c2d1-0000-7000-8000-0000000000aa","tool_name":"create_venue","http_method":"POST","request_path":"/venue","destructive":false,"summary":"Create Main Hall","context_link":"https://aistudio.google.com/app/prompts/123","status":"PENDING","approval_url":"https://studio.example.com/ai-actions/0198c2d1-0000-7000-8000-0000000000aa","expires_at":"2026-11-28T15:00:00Z"},"error":null}`)
	}))
	t.Cleanup(srv.Close)

	client, err := NewClient(srv.URL, "session-token")
	if err != nil {
		t.Fatal(err)
	}
	tool := Tool{
		Name:        "create_venue",
		Method:      "POST",
		Path:        "/venue",
		Description: "Create venue",
	}
	args := json.RawMessage(`{
		"summary": "Create Main Hall",
		"context_link": "https://aistudio.google.com/app/prompts/123",
		"body": {"org_id":"0198c2d1-0000-7000-8000-000000000001","name":"Main Hall"}
	}`)
	text, isError := Call(context.Background(), client, tool, args)
	if isError {
		t.Fatalf("unexpected error: %s", text)
	}
	if gotMethod != http.MethodPost || gotPath != "/aiaction/propose" {
		t.Fatalf("got %s %s, want POST /aiaction/propose", gotMethod, gotPath)
	}
	if gotPayload.ToolName != "create_venue" || gotPayload.HTTPMethod != "POST" || gotPayload.RequestPath != "/venue" {
		t.Fatalf("payload: %+v", gotPayload)
	}
	if gotPayload.Summary != "Create Main Hall" || gotPayload.ContextLink != "https://aistudio.google.com/app/prompts/123" {
		t.Fatalf("summary/context: %+v", gotPayload)
	}
	if gotContextHeader != "https://aistudio.google.com/app/prompts/123" {
		t.Fatalf("context header: %q", gotContextHeader)
	}
	if !strings.Contains(text, "PENDING HUMAN APPROVAL (NOT EXECUTED)") || !strings.Contains(text, "https://studio.example.com/ai-actions/0198c2d1-0000-7000-8000-0000000000aa") {
		t.Fatalf("formatted result: %s", text)
	}
}

func TestCallWriteValidatesSummaryAndContextLink(t *testing.T) {
	t.Parallel()

	client, err := NewClient("http://example.test", "session-token")
	if err != nil {
		t.Fatal(err)
	}
	tool := Tool{Name: "create_venue", Method: "POST", Path: "/venue"}

	if text, isErr := Call(context.Background(), client, tool, json.RawMessage(`{"body":{"name":"X"}}`)); !isErr || !strings.Contains(text, "summary is required") {
		t.Fatalf("missing summary: %v %s", isErr, text)
	}
	if text, isErr := Call(context.Background(), client, tool, json.RawMessage(`{"summary":"x","context_link":"javascript:alert(1)"}`)); !isErr || !strings.Contains(text, "http or https") {
		t.Fatalf("bad context_link: %v %s", isErr, text)
	}
	noBody := false
	bodyless := Tool{Name: "submit_poster", Method: "POST", Path: "/poster/{id}/submit", PathParams: []string{"id"}, HasBody: &noBody}
	if text, isErr := Call(context.Background(), client, bodyless, json.RawMessage(`{"id":"123","summary":"submit","body":{"a":1}}`)); !isErr || !strings.Contains(text, "does not accept a body") {
		t.Fatalf("bodyless write: %v %s", isErr, text)
	}
}

func TestCallSurfacesForbidden(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"error":"forbidden"}`)
	}))
	t.Cleanup(srv.Close)

	client, err := NewClient(srv.URL, "session-token")
	if err != nil {
		t.Fatal(err)
	}
	text, isError := Call(context.Background(), client, Tool{Name: "procurement_summary", Method: "GET", Path: "/procurement/summary"}, nil)
	if !isError || !strings.Contains(text, "HTTP 403") {
		t.Fatalf("text=%s isError=%v", text, isError)
	}
}

func TestStdioListsAnnotationsAndCalls(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/me" {
			t.Errorf("path %s", r.URL.Path)
		}
		_, _ = io.WriteString(w, `{"data":{"user":{"email":"admin@gmail.com"}}}`)
	}))
	t.Cleanup(srv.Close)

	client, err := NewClient(srv.URL, "session-token")
	if err != nil {
		t.Fatal(err)
	}
	tools := []Tool{
		{
			Name:        "whoami",
			Method:      "GET",
			Path:        "/auth/me",
			Description: "who",
		},
		{
			Name:        "cancel_procurement",
			Method:      "POST",
			Path:        "/procurement/{id}/cancel",
			PathParams:  []string{"id"},
			Destructive: true,
			Description: "cancel procurement",
		},
	}
	in := strings.NewReader(strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"whoami","arguments":{}}}`,
	}, "\n"))
	var out strings.Builder
	if err := NewServer(client, tools).Serve(context.Background(), in, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("responses %d: %s", len(lines), out.String())
	}
	if !strings.Contains(lines[1], `"readOnlyHint":true`) || !strings.Contains(lines[1], `"destructiveHint":true`) {
		t.Fatalf("list missing annotations: %s", lines[1])
	}
	if !strings.Contains(lines[2], "admin@gmail.com") || strings.Contains(lines[2], `"isError":true`) {
		t.Fatalf("call %s", lines[2])
	}
}
