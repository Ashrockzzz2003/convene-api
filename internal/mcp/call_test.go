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

func TestCallRejectsBody(t *testing.T) {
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

func TestStdioListsAndCalls(t *testing.T) {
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
	tools := []Tool{{
		Name:        "whoami",
		Method:      "GET",
		Path:        "/auth/me",
		Description: "who",
	}}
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
	if !strings.Contains(lines[1], `"whoami"`) {
		t.Fatalf("list %s", lines[1])
	}
	if !strings.Contains(lines[2], "admin@gmail.com") || strings.Contains(lines[2], `"isError":true`) {
		t.Fatalf("call %s", lines[2])
	}
}
