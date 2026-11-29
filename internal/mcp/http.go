package mcp

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// HTTP serves the MCP catalog as a Streamable HTTP endpoint.
// GET tools read Convene directly; write tools only propose pending HITL
// actions for out-of-band human approval in Convene Studio.
type HTTP struct {
	base     string
	fallback string
	server   *Server
}

func NewHTTP(baseURL, fallbackSession string, tools []Tool) (*HTTP, error) {
	base, err := ParseBaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	fallback := strings.TrimSpace(fallbackSession)
	return &HTTP{
		base:     base,
		fallback: fallback,
		server:   NewServer(nil, tools),
	}, nil
}

func (h *HTTP) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "ok")
	})
	mux.Handle("/mcp", h)
	mux.Handle("/mcp/", h)
	return mux
}

func (h *HTTP) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodOptions:
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, MCP-Protocol-Version, X-Convene-Context-Link")
		w.WriteHeader(http.StatusNoContent)
	case http.MethodPost:
		h.post(w, r)
	default:
		// Streamable HTTP has no long-lived GET stream. AI Studio does not use SSE.
		w.Header().Set("Allow", "POST, OPTIONS")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *HTTP) post(w http.ResponseWriter, r *http.Request) {
	if !acceptsJSON(r.Header.Get("Accept")) {
		http.Error(w, "accept must include application/json", http.StatusNotAcceptable)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "read body", http.StatusBadRequest)
		return
	}
	var req rpcRequest
	if err := json.Unmarshal(body, &req); err != nil || req.JSONRPC != "2.0" || req.Method == "" {
		writeRPC(w, rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32600, Message: "invalid request"},
		})
		return
	}
	client := h.clientFor(r)
	resp, ok := h.server.handle(r.Context(), req, client)
	if !ok {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	writeRPC(w, resp)
}

func (h *HTTP) clientFor(r *http.Request) *Client {
	token := bearerValue(r.Header.Get("Authorization"))
	if token == "" {
		token = h.fallback
	}
	if token == "" {
		return nil
	}
	client, err := NewClient(h.base, token)
	if err != nil {
		return nil
	}
	if link := strings.TrimSpace(r.Header.Get("X-Convene-Context-Link")); link != "" {
		client = client.WithContextLink(link)
	}
	return client
}

func bearerValue(header string) string {
	const prefix = "bearer "
	if len(header) < len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return ""
	}
	token := strings.TrimSpace(header[len(prefix):])
	if token == "" || strings.ContainsAny(token, " \t\r\n") {
		return ""
	}
	return token
}

func acceptsJSON(accept string) bool {
	if strings.TrimSpace(accept) == "" {
		return true
	}
	return strings.Contains(strings.ToLower(accept), "application/json") || strings.Contains(accept, "*/*")
}

func writeRPC(w http.ResponseWriter, resp rpcResponse) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(resp)
}
