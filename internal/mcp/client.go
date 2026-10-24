package mcp

import (
	"context"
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
	base    string
	session string
	http    *http.Client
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
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.session)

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
