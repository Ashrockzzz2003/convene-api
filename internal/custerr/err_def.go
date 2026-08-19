package custerr

import "strconv"

type AppErrOption func(*AppError)

type AppError struct {
	Err               error
	Code              ErrorCode
	Kind              ErrorKind
	Message           string
	Title             string
	FormatValues      any
	TitleFormatValues any
	Data              map[string]any
	ErrOrigin         string
	OverrideToDefault bool
}

func (e AppError) Error() string {
	switch {
	case e.Message != "" && e.Err != nil:
		return e.Message + ": " + e.Err.Error()
	case e.Message != "":
		return e.Message
	case e.Err != nil:
		return e.Err.Error()
	case e.Code != 0:
		return strconv.Itoa(int(e.Code))
	case e.Kind != "":
		return string(e.Kind)
	default:
		return "application error"
	}
}

func (e AppError) Unwrap() error {
	return e.Err
}

func NewBasicAppError(code ErrorCode, kind ErrorKind) AppError {
	return AppError{
		Code: code,
		Kind: kind,
	}
}

// func WrapError(msg string, err error) error {
// 	ae, ok := IsCustErr(err)
// 	if ok {
// 		return ae.SetCustAppError(SetErr(errors.Wrap(ae.GetErr(), msg)))
// 	}
// 	err = errors.Wrap(err, msg)
// 	ret
// }

func IsCustErr(err error) (AppError, bool) {
	custErr, ok := err.(AppError)
	return custErr, ok
}
