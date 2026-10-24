package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

type callArgs struct {
	pathParams map[string]string
	query      url.Values
}

// Call runs one catalog tool and returns the text the harness should show.
// API failures stay in the text with isError set, so a 403 is the user's
// permission and not an MCP crash.
func Call(ctx context.Context, client *Client, tool Tool, arguments json.RawMessage) (string, bool) {
	args, err := parseArgs(tool, arguments)
	if err != nil {
		return err.Error(), true
	}
	path, err := fillPath(tool.Path, args.pathParams)
	if err != nil {
		return err.Error(), true
	}
	status, body, err := client.Do(ctx, path, args.query)
	if err != nil {
		return "request failed: " + err.Error(), true
	}
	text := fmt.Sprintf("HTTP %d\n%s", status, strings.TrimSpace(string(body)))
	return text, status >= 400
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
	if body, ok := payload["body"]; ok && string(body) != "null" {
		return out, fmt.Errorf("this MCP is read-only and does not accept a body")
	}
	delete(payload, "body")

	allowed := map[string]struct{}{"query": {}}
	for _, name := range tool.PathParams {
		allowed[name] = struct{}{}
	}
	for key := range payload {
		if _, ok := allowed[key]; !ok {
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
	return out, nil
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
