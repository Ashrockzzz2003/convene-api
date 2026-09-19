package request

import (
	"context"
	"fmt"
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
	"github.com/go-chi/render"
)

type Validatable interface {
	Validate() error
}

func Validate[T Validatable](w http.ResponseWriter, r *http.Request, ctx context.Context, log *logger.Logger, resp *response.Response) (*T, error) {
	var req T

	if err := render.DecodeJSON(r.Body, &req); err != nil {
		log.Error(ctx, fmt.Sprintf("validateRequest(DecodeJSON) errored"), logger.Err(err))
		appErr := custerr.ReqBodyReadError.SetCustAppError(custerr.SetErr(err))
		resp.HTTPFail(r, w, literals.FailedToDecodeReq, appErr)
		return nil, appErr
	}

	if err := req.Validate(); err != nil {
		log.Error(ctx, fmt.Sprintf("validateRequest(Validate) errored"), logger.Err(err))
		appErr := custerr.InvalidReqError.SetCustAppError(
			custerr.SetErr(err),
			custerr.SetMessage(err.Error()),
		)
		resp.HTTPFail(r, w, literals.FailedToValidateReq, appErr)
		return nil, appErr
	}

	return &req, nil
}
