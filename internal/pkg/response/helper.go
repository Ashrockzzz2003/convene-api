package response

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

func jsonEncodeAndWrite(
	req *http.Request,
	w http.ResponseWriter,
	log *logger.Logger,
	responseData *ApiResponse,
) {
	ctx := req.Context()
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	w.Header().Set("Content-Security-Policy", "default-src 'self'")

	httpStatusCode := req.Context().Value(literals.HttpStatusCode).(string)
	statusCode, err := strconv.Atoi(httpStatusCode)
	if err != nil {
		log.Error(ctx, "jsonEncodeWrite | failed to convert string to int for http status code", logger.Err(err))
	}

	if err := encoder.Encode(responseData); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		ctx = context.WithValue(ctx, literals.HttpStatusCode, strconv.Itoa(http.StatusInternalServerError))
		ctx = context.WithValue(ctx, literals.ResponseBody, responseData)
		*req = *req.WithContext(ctx)
		log.Error(ctx, "failed to marshal data", logger.Err(err))
		w.Write([]byte(literals.DefJsonErrResponse))
	} else if statusCode >= http.StatusBadRequest {
		ctx = context.WithValue(ctx, literals.ResponseBody, responseData)
		*req = *req.WithContext(ctx)
	}
}

func getCustAppError(req *http.Request, err error) custerr.AppError {
	if ae, ok := custerr.IsCustErr(err); ok {
		return ae
	}

	return custerr.DefInternalError.SetCustAppError(
		custerr.SetErr(err),
		custerr.SetTitle(custerr.DefaultErrorTitle),
		custerr.SetMessage(custerr.DefaultErrorDescription),
	)
}
