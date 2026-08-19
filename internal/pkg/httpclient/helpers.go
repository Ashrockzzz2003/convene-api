package httpclient

import (
	"context"
	"net/http"
)

type HttpConfig struct {
	BaseURL                string
	TimeoutSeconds         int
	InsecureSkipVerify     bool
	MaxIdleConns           int
	MaxIdleConnsPerHost    int
	MaxConnsPerHost        int
	IdleConnTimeoutSeconds int
	ResponseBodyLogBytes   int
	RequestIDHeader        string
}

type Doer interface {
	Do(ctx context.Context, params RequestParams) (*http.Response, error)
	DoJSON(ctx context.Context, params RequestParams, responseData any) error
	DoXML(ctx context.Context, params RequestParams, responseData any) error
}

// var _ Doer = (*HttpClient)(nil)

type HttpError struct {
	StatusCode int
	Status     string
	Body       []byte
	URL        string
}

func (e *HttpError) Error() string { return string(e.Body) }

func envelopeRequestBody(body any) any {
	if body == nil {
		return nil
	}
	return map[string]any{"data": body}
}
