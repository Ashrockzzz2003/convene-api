package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

const protocolVersion = "2024-11-05"

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolResult struct {
	Content []textContent `json:"content"`
	IsError bool          `json:"isError"`
}

type textContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// Server is the stdio MCP process.
type Server struct {
	client *Client
	tools  []Tool
	byName map[string]Tool
}

func NewServer(client *Client, tools []Tool) *Server {
	byName := make(map[string]Tool, len(tools))
	for _, tool := range tools {
		byName[tool.Name] = tool
	}
	return &Server{client: client, tools: tools, byName: byName}
}

// Serve reads newline-delimited JSON-RPC from in and writes responses to out.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	dec := json.NewDecoder(in)
	bw := bufio.NewWriter(out)
	enc := json.NewEncoder(bw)
	enc.SetEscapeHTML(false)
	for {
		var req rpcRequest
		if err := dec.Decode(&req); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		resp, ok := s.handle(ctx, req, s.client)
		if !ok {
			continue
		}
		if err := enc.Encode(resp); err != nil {
			return err
		}
		if err := bw.Flush(); err != nil {
			return err
		}
	}
}

func (s *Server) handle(ctx context.Context, req rpcRequest, client *Client) (rpcResponse, bool) {
	if len(req.ID) == 0 || string(req.ID) == "null" {
		return rpcResponse{}, false
	}
	resp := rpcResponse{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		version := protocolVersion
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &params)
		if params.ProtocolVersion != "" {
			version = params.ProtocolVersion
		}
		resp.Result = map[string]any{
			"protocolVersion": version,
			"capabilities": map[string]any{
				"tools": map[string]any{"listChanged": false},
			},
			"serverInfo": map[string]any{
				"name":    "convene",
				"version": "0.2.0",
			},
		}
	case "tools/list":
		resp.Result = map[string]any{"tools": s.toolList()}
	case "tools/call":
		resp.Result = s.callTool(ctx, client, req.Params)
	case "ping":
		resp.Result = map[string]any{}
	default:
		resp.Error = &rpcError{Code: -32601, Message: "method not found"}
	}
	return resp, true
}

func (s *Server) toolList() []map[string]any {
	list := make([]map[string]any, 0, len(s.tools))
	for _, tool := range s.tools {
		desc := tool.Description
		if tool.IsWrite() {
			desc += " Proposes a pending action requiring out-of-band human approval in Convene Studio before execution."
		}
		list = append(list, map[string]any{
			"name":        tool.Name,
			"description": desc,
			"inputSchema": inputSchema(tool),
			"annotations": toolAnnotations(tool),
		})
	}
	return list
}

func toolAnnotations(tool Tool) map[string]any {
	if !tool.IsWrite() {
		return map[string]any{
			"readOnlyHint":    true,
			"destructiveHint": false,
			"idempotentHint":  true,
			"openWorldHint":   false,
		}
	}
	return map[string]any{
		"readOnlyHint":    false,
		"destructiveHint": tool.IsDestructive(),
		"idempotentHint":  tool.Method == "PUT",
		"openWorldHint":   false,
	}
}

func inputSchema(tool Tool) map[string]any {
	props := map[string]any{}
	required := []string{}
	for _, name := range tool.PathParams {
		props[name] = map[string]any{
			"type":        "string",
			"description": "Path parameter " + name,
		}
		required = append(required, name)
	}
	queryProps := map[string]any{}
	for _, key := range tool.Query {
		prop := map[string]any{"type": "string"}
		if vals := tool.QueryEnums[key]; len(vals) > 0 {
			enum := make([]any, len(vals))
			for i, val := range vals {
				enum[i] = val
			}
			prop["enum"] = enum
			prop["description"] = "One of: " + strings.Join(vals, ", ")
		}
		queryProps[key] = prop
	}
	querySchema := map[string]any{
		"type":                 "object",
		"additionalProperties": map[string]any{"type": "string"},
		"description":          "Optional URL query. Values are strings.",
	}
	if len(queryProps) > 0 {
		querySchema["properties"] = queryProps
	}
	if !tool.IsWrite() || len(tool.Query) > 0 {
		props["query"] = querySchema
	}
	if tool.IsWrite() {
		props["summary"] = map[string]any{
			"type":        "string",
			"description": "Concise human-readable summary of what this write will change and why (shown on the HITL approval screen).",
		}
		required = append(required, "summary")
		props["context_link"] = map[string]any{
			"type":        "string",
			"description": "Optional HTTP(S) link to the AI conversation initiating this write (stored in the permanent audit log).",
		}
		if tool.AcceptsBody() {
			props["body"] = bodyInputSchema(tool)
		}
	}
	schema := map[string]any{
		"type":                 "object",
		"properties":           props,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func bodyInputSchema(tool Tool) map[string]any {
	if len(tool.BodySchema) == 0 {
		bodyDesc := "JSON request body object."
		if tool.BodyHint != "" {
			bodyDesc = "JSON request body object. " + tool.BodyHint
		}
		return map[string]any{
			"type":                 "object",
			"additionalProperties": true,
			"description":          bodyDesc,
		}
	}
	out := make(map[string]any, len(tool.BodySchema)+1)
	for key, value := range tool.BodySchema {
		out[key] = value
	}
	if _, ok := out["description"]; !ok && tool.BodyHint != "" {
		out["description"] = tool.BodyHint
	}
	return out
}

func (s *Server) callTool(ctx context.Context, client *Client, params json.RawMessage) toolResult {
	var call struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &call); err != nil || call.Name == "" {
		return textResult("tool name is required", true)
	}
	tool, ok := s.byName[call.Name]
	if !ok {
		return textResult(fmt.Sprintf("unknown tool %s", call.Name), true)
	}
	if client == nil {
		return textResult("Authorization Bearer session is required", true)
	}
	text, isError := Call(ctx, client, tool, call.Arguments)
	return textResult(text, isError)
}

func textResult(text string, isError bool) toolResult {
	return toolResult{
		Content: []textContent{{Type: "text", Text: text}},
		IsError: isError,
	}
}
