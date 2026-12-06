package aiaction

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"

	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/cookieutils"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// ExecRequest is the frozen HTTP mutation dispatched once a human approves an
// AI-proposed write action.
type ExecRequest struct {
	ActionID           uuid.UUID
	Method             string
	Path               string
	Query              map[string]string
	Body               []byte
	SessionCookieToken string
}

// ExecutorFunc executes one approved write action against the Convene API.
type ExecutorFunc func(ctx context.Context, req ExecRequest) (statusCode int, body []byte, err error)

var (
	globalExecMu sync.RWMutex
	globalExec   ExecutorFunc
)

// SetRouter wires the mounted Convene API root handler so approved AI actions
// execute in-process under the approver's live browser session cookie.
func SetRouter(handler http.Handler, apiPrefix string) {
	prefix := strings.TrimRight(strings.TrimSpace(apiPrefix), "/")
	SetExecutor(func(ctx context.Context, execReq ExecRequest) (int, []byte, error) {
		if handler == nil {
			return 0, nil, fmt.Errorf("api router is not configured")
		}
		target := prefix + execReq.Path
		if len(execReq.Query) > 0 {
			vals := url.Values{}
			for k, v := range execReq.Query {
				if strings.TrimSpace(v) != "" {
					vals.Set(k, v)
				}
			}
			if enc := vals.Encode(); enc != "" {
				target += "?" + enc
			}
		}
		var reader *bytes.Reader
		if len(execReq.Body) > 0 {
			reader = bytes.NewReader(execReq.Body)
		} else {
			reader = bytes.NewReader(nil)
		}
		// Reset chi's RouteContext so in-process dispatch does not inherit the
		// outer /aiaction/{id}/approve routing state from ctx.
		dispatchCtx := context.WithValue(ctx, chi.RouteCtxKey, chi.NewRouteContext())
		httpReq, err := http.NewRequestWithContext(dispatchCtx, execReq.Method, target, reader)
		if err != nil {
			return 0, nil, err
		}
		httpReq.Header.Set("Accept", "application/json")
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("X-Convene-AI-Action-ID", execReq.ActionID.String())
		httpReq.AddCookie(&http.Cookie{
			Name:  cookieutils.SessionCookieName,
			Value: execReq.SessionCookieToken,
		})

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httpReq)
		return rec.Code, rec.Body.Bytes(), nil
	})
}

// SetExecutor sets the process-wide executor function.
func SetExecutor(fn ExecutorFunc) {
	globalExecMu.Lock()
	globalExec = fn
	globalExecMu.Unlock()
}

func getGlobalExecutor() ExecutorFunc {
	globalExecMu.RLock()
	fn := globalExec
	globalExecMu.RUnlock()
	return fn
}
