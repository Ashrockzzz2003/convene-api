package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxResponseBytes = 512 * 1024

// Client forwards one catalog call to the Convene API as the logged-in user.
type Client struct {
	base        string
	session     string
	contextLink string
	http        *http.Client
}

func NewClient(baseURL, session string) (*Client, error) {
	base, err := ParseBaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	session = strings.TrimSpace(session)
	if session == "" || strings.ContainsAny(session, " \t\r\n") {
		return nil, fmt.Errorf("CONVENE_SESSION is required")
	}
	return &Client{
		base:    base,
		session: session,
		http:    &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// WithContextLink returns a shallow copy of Client carrying a default AI
// conversation context link (for example from X-Convene-Context-Link).
func (c *Client) WithContextLink(link string) *Client {
	if c == nil {
		return nil
	}
	cp := *c
	cp.contextLink = strings.TrimSpace(link)
	return &cp
}

func (c *Client) ContextLink() string {
	if c == nil {
		return ""
	}
	return c.contextLink
}

// ParseBaseURL checks the Convene API prefix the MCP calls.
func ParseBaseURL(baseURL string) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	parsed, err := url.Parse(base)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("CONVENE_BASE_URL must be an absolute URL")
	}
	return base, nil
}

// Do performs a GET. query may be nil.
func (c *Client) Do(ctx context.Context, path string, query url.Values) (int, []byte, error) {
	endpoint := c.base + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, nil, err
	}
	return c.send(req, "")
}

// PostJSON posts a JSON payload to path (used exclusively to propose HITL
// write actions at /aiaction/propose).
func (c *Client) PostJSON(ctx context.Context, path string, payload any, contextLink string) (int, []byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, bytes.NewReader(raw))
	if err != nil {
		return 0, nil, err
	}
	return c.send(req, contextLink)
}

func (c *Client) send(req *http.Request, contextLink string) (int, []byte, error) {
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.session)
	if link := strings.TrimSpace(contextLink); link != "" {
		req.Header.Set("X-Convene-Context-Link", link)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	truncated := false
	if len(body) > maxResponseBytes {
		body = body[:maxResponseBytes]
		truncated = true
	}
	if truncated {
		body = append(body, []byte("\n[truncated]")...)
	}
	return resp.StatusCode, body, nil
}
