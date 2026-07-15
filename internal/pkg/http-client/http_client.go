package httpclient

import (
	"context"
	"net/http"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

// Wrapper over a tuned *http.Client and is safe for concurrent use.
type HttpClient struct {
	httpClient *http.Client
	logger     *logger.Logger
	config     HttpConfig
}

// Describes a single outbound call
type RequestParams struct {
	Method      string
	BaseURL     string
	Endpoint    string
	RequestBody any
	Headers     map[string]string
	QueryParams map[string]string
}

// The returned client should be createed once
func NewHttpClient(ctx context.Context, log *logger.Logger) (*HttpClient, error) {
	var cfg HttpConfig

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = cfg.MaxIdleConns
	transport.MaxIdleConnsPerHost = cfg.MaxIdleConnsPerHost
	transport.MaxConnsPerHost = cfg.MaxConnsPerHost
	transport.IdleConnTimeout = time.Duration(cfg.IdleConnTimeoutSeconds) * time.Second
	transport.ForceAttemptHTTP2 = true

	return &HttpClient{
		logger: log,
		config: cfg,
		httpClient: &http.Client{
			Timeout:   time.Duration(cfg.TimeoutSeconds) * time.Second,
			Transport: transport,
		},
	}, nil
}
