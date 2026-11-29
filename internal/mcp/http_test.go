package mcp

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPInitializeAndCall(t *testing.T) {
	t.Parallel()

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer staff-token" {
			t.Errorf("auth %q", r.Header.Get("Authorization"))
		}
		switch r.URL.Path {
		case "/auth/me":
			_, _ = io.WriteString(w, `{"data":{"user":{"email":"admin@gmail.com"}}}`)
		case "/aiaction/propose":
			raw, _ := io.ReadAll(r.Body)
			var payload proposePayload
			_ = json.Unmarshal(raw, &payload)
			if payload.ContextLink != "https://aistudio.google.com/chat/abc" {
				t.Errorf("expected header fallback context_link, got %q", payload.ContextLink)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"data":{"id":"0198c2d1-0000-7000-8000-0000000000bb","tool_name":"create_venue","http_method":"POST","request_path":"/venue","destructive":false,"summary":"Create Hall","context_link":"https://aistudio.google.com/chat/abc","status":"PENDING","approval_url":"/ai-actions/0198c2d1-0000-7000-8000-0000000000bb","expires_at":"2026-11-28T15:00:00Z"},"error":null}`)
		default:
			t.Errorf("unexpected upstream path %s", r.URL.Path)
		}
	}))
	t.Cleanup(upstream.Close)

	mcpHTTP, err := NewHTTP(upstream.URL, "", []Tool{
		{
			Name:        "whoami",
			Method:      "GET",
			Path:        "/auth/me",
			Description: "who",
		},
		{
			Name:        "create_venue",
			Method:      "POST",
			Path:        "/venue",
			Description: "create venue",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(mcpHTTP.Handler())
	t.Cleanup(srv.Close)

	initBody := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"ai-studio","version":"0"}}}`
	initResp := postMCP(t, srv.URL+"/mcp", "", "", initBody)
	if initResp.Code != http.StatusOK || !strings.Contains(initResp.Body.String(), `"name":"convene"`) {
		t.Fatalf("initialize %d %s", initResp.Code, initResp.Body.String())
	}

	note := postMCP(t, srv.URL+"/mcp", "", "", `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if note.Code != http.StatusAccepted {
		t.Fatalf("notification %d", note.Code)
	}

	call := postMCP(t, srv.URL+"/mcp", "staff-token", "", `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"whoami","arguments":{}}}`)
	if call.Code != http.StatusOK || !strings.Contains(call.Body.String(), "admin@gmail.com") || strings.Contains(call.Body.String(), `"isError":true`) {
		t.Fatalf("call %d %s", call.Code, call.Body.String())
	}

	writeCall := postMCP(t, srv.URL+"/mcp", "staff-token", "https://aistudio.google.com/chat/abc", `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"create_venue","arguments":{"summary":"Create Hall","body":{"name":"Hall A"}}}}`)
	if writeCall.Code != http.StatusOK || !strings.Contains(writeCall.Body.String(), "PENDING HUMAN APPROVAL") || strings.Contains(writeCall.Body.String(), `"isError":true`) {
		t.Fatalf("writeCall %d %s", writeCall.Code, writeCall.Body.String())
	}

	missing := postMCP(t, srv.URL+"/mcp", "", "", `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"whoami","arguments":{}}}`)
	if !strings.Contains(missing.Body.String(), "Bearer session is required") {
		t.Fatalf("missing auth %s", missing.Body.String())
	}

	getReq, err := http.NewRequest(http.MethodGet, srv.URL+"/mcp", nil)
	if err != nil {
		t.Fatal(err)
	}
	getResp, err := srv.Client().Do(getReq)
	if err != nil {
		t.Fatal(err)
	}
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET %d", getResp.StatusCode)
	}
}

func postMCP(t *testing.T, url, token, contextLink, body string) *httptest.ResponseRecorder {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if contextLink != "" {
		req.Header.Set("X-Convene-Context-Link", contextLink)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	rec.Code = resp.StatusCode
	rec.Body.Write(raw)
	return rec
}
