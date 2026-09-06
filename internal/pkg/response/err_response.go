package response

import (
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/regex"
)

func CustErrToResp(err custerr.AppError, opts ...ErrRespOption) *ErrResponse {
	devErrString := regex.MaskIps(err.Error()).(string)

	resp := &ErrResponse{
		Type:      err.GetKind().String(),
		Code:      err.GetCode().String(),
		DevErrLog: devErrString,
		Description: ErrDescription{
			Title:   err.GetTitle(),
			Message: err.GetMessage(),
			Data:    err.GetData(),
		},
	}

	// TODO: For lower environments, send DevErr to UI

	for _, opt := range opts {
		opt(resp)
	}
	return resp
}
