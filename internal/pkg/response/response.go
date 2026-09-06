package response

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/sessionutils"
)

type Response struct {
	*logger.Logger
	sessionutils.SessionToken
}

func NewResponse(
	logger *logger.Logger,
	sessionToken sessionutils.SessionToken,
) *Response {
	return &Response{
		Logger:       logger,
		SessionToken: sessionToken,
	}
}

// HTTPSuccess will send success response where error will be nil and result may
// or may not be nil. status code for the response is expected.
func (r *Response) HTTPSuccess(req *http.Request, w http.ResponseWriter, status int, data any) {
	resp := &ApiResponse{
		Data: data,
	}
	ctx := req.Context()
	ctx = context.WithValue(ctx, literals.ResponseBody, resp)
	*req = *req.WithContext(ctx)
	r.writeHTTPResponse(req, w, status, resp)
}

// HTTPFail will send status code > 300. The response will contain non-nil
// AppError and nil result. Status code is computer from error. If error is not
// an AppError then default AppError will be used to send the error response.
// HTTPFail will itself log the error message, so there is no need for logging
// error in controller layer.
func (r *Response) HTTPFail(req *http.Request, w http.ResponseWriter, logMsg string, err error, opts ...ErrRespOption) {

	ae := getCustAppError(req, err)
	r.Error(req.Context(), logMsg, logger.Err(ae))
	r.writeErrResponse(req, w, ae, opts...)
}

func (r *Response) writeErrResponse(req *http.Request, w http.ResponseWriter,
	appErr custerr.AppError, opts ...ErrRespOption) {

	resp := &ApiResponse{
		Error: CustErrToResp(appErr, opts...),
	}

	r.Info(req.Context(), "final error response",
		logger.String("Code", resp.Error.Code),
		logger.String("Type", resp.Error.Type),
		logger.String("Severity", resp.Error.Description.Severity),
		logger.String("Title", resp.Error.Description.Severity),
		logger.String("Description", resp.Error.Description.Message),
		logger.String("DesType", resp.Error.Description.Type),
	)

	w.Header().Set(literals.HeaderErrorCode, resp.Error.Code)
	r.writeHTTPResponse(req, w, appErr.GetKind().GetHTTPStatus(), resp)
}

func (r *Response) writeHTTPResponse(req *http.Request, w http.ResponseWriter,
	status int, resp *ApiResponse) {

	// We are writing status only if it's not StatusOK. As WriteHeader can be
	// called only once, we cannot overwrite already written StatusOK. If we
	// don't write then by default it sends StatusOK, so we are relying on
	// that and leaving scope to pass error status later
	if status != http.StatusOK {
		w.WriteHeader(status)
	}

	ctx := req.Context()
	ctx = context.WithValue(ctx, literals.HttpStatusCode, strconv.Itoa(status))
	// TODO: Add userId, deviceId, tokenType and other values

	*req = *req.WithContext(ctx)
	jsonEncodeAndWrite(req, w, r.Logger, resp)
}

func (r *Response) getSessionToken(ctx context.Context) (string, error) {
	sessionToken, err := r.SessionToken.GetSessionToken(ctx)
	if sessionToken == "" {
		r.Logger.Warn(ctx, "generated empty session token", logger.Err(err))
		return "", fmt.Errorf("failed to get session token")
	}
	return sessionToken, nil
}
