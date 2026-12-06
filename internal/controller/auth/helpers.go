package auth

import (
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
)

func registrationError(err error) error {
	return custerr.NewBasicAppError("", custerr.ERR_KIND_INVALID_REQUEST).SetCustAppError(custerr.SetErr(err))
}

func verificationError(err error) error {
	return custerr.NewBasicAppError("", custerr.ERR_KIND_AUTH_FAILED).SetCustAppError(custerr.SetErr(err))
}
