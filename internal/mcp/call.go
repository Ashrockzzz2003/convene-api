package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

type callArgs struct {
	pathParams  map[string]string
	query       url.Values
	body        json.RawMessage
	summary     string
	contextLink string
}

type proposePayload struct {
	ToolName     string            `json:"tool_name"`
	HTTPMethod   string            `json:"http_method"`
	RequestPath  string            `json:"request_path"`
	RequestQuery map[string]string `json:"request_query,omitempty"`
	RequestBody  json.RawMessage   `json:"request_body,omitempty"`
	Summary      string            `json:"summary"`
	ContextLink  string            `json:"context_link,omitempty"`
}

// Call runs one catalog tool and returns the text the harness should show.
// GET tools call the API directly; write tools NEVER execute the target route
// and instead create a PENDING human-approval action via POST /aiaction/propose.
func Call(ctx context.Context, client *Client, tool Tool, arguments json.RawMessage) (string, bool) {
	args, err := parseArgs(tool, arguments)
	if err != nil {
		return err.Error(), true
	}
	path, err := fillPath(tool.Path, args.pathParams)
	if err != nil {
		return err.Error(), true
	}
	if !tool.IsWrite() {
		status, body, err := client.Do(ctx, path, args.query)
		if err != nil {
			return "request failed: " + err.Error(), true
		}
		text := fmt.Sprintf("HTTP %d\n%s", status, strings.TrimSpace(string(body)))
		return text, status >= 400
	}

	if IsForbiddenWritePath(path) {
		return fmt.Sprintf("write path %q is not allowed for MCP writes", path), true
	}
	contextLink := args.contextLink
	if contextLink == "" {
		contextLink = client.ContextLink()
	}
	if contextLink != "" {
		if err := validateHTTPURL(contextLink); err != nil {
			return err.Error(), true
		}
	}

	queryMap := map[string]string{}
	for k := range args.query {
		if v := strings.TrimSpace(args.query.Get(k)); v != "" {
			queryMap[k] = v
		}
	}
	status, body, err := client.PostJSON(ctx, "/aiaction/propose", proposePayload{
		ToolName:     tool.Name,
		HTTPMethod:   tool.Method,
		RequestPath:  path,
		RequestQuery: queryMap,
		RequestBody:  args.body,
		Summary:      args.summary,
		ContextLink:  contextLink,
	}, contextLink)
	if err != nil {
		return "proposal failed: " + err.Error(), true
	}
	if status >= 400 {
		return fmt.Sprintf("HTTP %d\n%s", status, strings.TrimSpace(string(body))), true
	}
	return formatProposalResult(body), false
}

func formatProposalResult(raw []byte) string {
	var env struct {
		Data struct {
			ID          string `json:"id"`
			ToolName    string `json:"tool_name"`
			HTTPMethod  string `json:"http_method"`
			RequestPath string `json:"request_path"`
			Destructive bool   `json:"destructive"`
			Summary     string `json:"summary"`
			ContextLink string `json:"context_link"`
			Status      string `json:"status"`
			ApprovalURL string `json:"approval_url"`
			ExpiresAt   string `json:"expires_at"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil || env.Data.ID == "" {
		return fmt.Sprintf("PENDING HUMAN APPROVAL (NOT EXECUTED)\n%s", strings.TrimSpace(string(raw)))
	}
	d := env.Data
	var b strings.Builder
	b.WriteString("PENDING HUMAN APPROVAL (NOT EXECUTED)\n")
	b.WriteString(fmt.Sprintf("Action ID: %s\n", d.ID))
	b.WriteString(fmt.Sprintf("Tool: %s (%s %s)\n", d.ToolName, d.HTTPMethod, d.RequestPath))
	b.WriteString(fmt.Sprintf("Destructive: %t\n", d.Destructive))
	b.WriteString(fmt.Sprintf("Summary: %s\n", d.Summary))
	if d.ContextLink != "" {
		b.WriteString(fmt.Sprintf("Context link: %s\n", d.ContextLink))
	}
	b.WriteString(fmt.Sprintf("Approval URL: %s\n", d.ApprovalURL))
	b.WriteString(fmt.Sprintf("Expires at: %s\n", d.ExpiresAt))
	b.WriteString("\nAsk the human to review and approve this write in Convene Studio at the Approval URL above. ")
	b.WriteString("Do NOT claim the change succeeded until approved (check status with get_ai_action).")
	return b.String()
}

func parseArgs(tool Tool, raw json.RawMessage) (callArgs, error) {
	out := callArgs{pathParams: map[string]string{}, query: url.Values{}}
	if len(raw) == 0 || string(raw) == "null" {
		raw = []byte("{}")
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return out, fmt.Errorf("arguments must be an object")
	}

	if !tool.IsWrite() {
		if body, ok := payload["body"]; ok && string(body) != "null" {
			return out, fmt.Errorf("tool %s is read-only and does not accept a body", tool.Name)
		}
		delete(payload, "body")
	}

	allowed := map[string]struct{}{"query": {}}
	for _, name := range tool.PathParams {
		allowed[name] = struct{}{}
	}
	if tool.IsWrite() {
		allowed["summary"] = struct{}{}
		allowed["context_link"] = struct{}{}
		if tool.AcceptsBody() {
			allowed["body"] = struct{}{}
		}
	}
	for key := range payload {
		if _, ok := allowed[key]; !ok {
			if key == "body" && tool.IsWrite() && !tool.AcceptsBody() {
				return out, fmt.Errorf("tool %s does not accept a body", tool.Name)
			}
			return out, fmt.Errorf("unknown argument %s", key)
		}
	}

	for _, name := range tool.PathParams {
		rawValue, ok := payload[name]
		if !ok {
			return out, fmt.Errorf("missing path parameter %s", name)
		}
		value, err := jsonString(rawValue)
		if err != nil || strings.TrimSpace(value) == "" {
			return out, fmt.Errorf("path parameter %s must be a string", name)
		}
		out.pathParams[name] = strings.TrimSpace(value)
	}

	if rawQuery, ok := payload["query"]; ok && string(rawQuery) != "null" {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(rawQuery, &fields); err != nil {
			return out, fmt.Errorf("query must be an object of strings")
		}
		for key, rawValue := range fields {
			value, err := jsonString(rawValue)
			if err != nil {
				return out, fmt.Errorf("query %s must be a string", key)
			}
			if strings.TrimSpace(value) == "" {
				continue
			}
			out.query.Set(key, strings.TrimSpace(value))
		}
	}

	if tool.IsWrite() {
		rawSummary, ok := payload["summary"]
		if !ok {
			return out, fmt.Errorf("summary is required for write tools")
		}
		summary, err := jsonString(rawSummary)
		if err != nil || strings.TrimSpace(summary) == "" {
			return out, fmt.Errorf("summary must be a non-empty string")
		}
		out.summary = strings.TrimSpace(summary)

		if rawLink, ok := payload["context_link"]; ok && string(rawLink) != "null" {
			link, err := jsonString(rawLink)
			if err != nil {
				return out, fmt.Errorf("context_link must be a string")
			}
			link = strings.TrimSpace(link)
			if link != "" {
				if err := validateHTTPURL(link); err != nil {
					return out, err
				}
				out.contextLink = link
			}
		}

		if rawBody, ok := payload["body"]; ok {
			trimmed := bytes.TrimSpace(rawBody)
			if len(trimmed) > 0 && string(trimmed) != "null" {
				if trimmed[0] != '{' {
					return out, fmt.Errorf("body must be a JSON object")
				}
				out.body = append(json.RawMessage(nil), trimmed...)
			}
		}
	}
	return out, nil
}

func validateHTTPURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("context_link must be a valid http or https URL")
	}
	return nil
}

func jsonString(raw json.RawMessage) (string, error) {
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", err
	}
	return value, nil
}

func fillPath(pattern string, params map[string]string) (string, error) {
	missing := []string{}
	out := pathParamRE.ReplaceAllStringFunc(pattern, func(match string) string {
		name := match[1 : len(match)-1]
		value := params[name]
		if value == "" {
			missing = append(missing, name)
			return match
		}
		return url.PathEscape(value)
	})
	if len(missing) > 0 {
		return "", fmt.Errorf("missing path parameter %s", strings.Join(missing, ", "))
	}
	return out, nil
}
