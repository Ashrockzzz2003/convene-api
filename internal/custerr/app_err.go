package custerr

import (
	"github.com/pkg/errors"
	"go.uber.org/multierr"
)

type AppErrOption func(*AppError)

type AppError struct {
	Err               error
	Code              ErrorCode
	Kind              ErrorKind
	Message           string
	Title             string
	FormatValues      []any
	TitleFormatValues []any
	Data              map[string]any
	ErrOrigin         string
	OverrideToDefault bool
}

func NewBasicAppError(code ErrorCode, kind ErrorKind) AppError {
	return AppError{
		Code: code,
		Kind: kind,
	}
}

func (e AppError) Error() string {
	switch {
	case e.Message != "" && e.Err != nil:
		return e.Message + ": " + e.Err.Error()
	case e.Message != "":
		return e.Message
	case e.Err != nil:
		return e.Err.Error()
	case e.Code != "":
		return string(e.Code)
	case e.Kind != "":
		return string(e.Kind)
	default:
		return "application error"
	}
}

func (e AppError) GetMessage() string {
	return e.Message
}

func (e AppError) GetTitle() string {
	return e.Title
}

func (e AppError) GetErr() error {
	return e.Err
}

func (e AppError) GetCode() ErrorCode {
	return e.Code
}

func (e AppError) GetKind() ErrorKind {
	return e.Kind
}

func (e AppError) GetData() map[string]any {
	return e.Data
}

func (e AppError) GetOverRideErrMsg() string {
	return e.GetErr().Error()
}

func (e AppError) SetCustAppError(opts ...AppErrOption) AppError {
	for _, opt := range opts {
		opt(&e)
	}
	return e
}

func (e AppError) SetFormatValues(formatValues ...any) AppError {
	e.FormatValues = append(e.FormatValues, formatValues...)
	return e
}

func (e AppError) SetTitleFormatValues(titleFormatValues ...any) AppError {
	e.TitleFormatValues = append(e.TitleFormatValues, titleFormatValues...)
	return e
}

func SetErrCode(code ErrorCode) AppErrOption {
	return func(ae *AppError) {
		ae.Code = code
	}
}

// TODO: Handle multierr
func SetErr(err error) AppErrOption {
	return func(ae *AppError) {
		ae.Err = multierr.Append(ae.Err, err)
	}
}

func SetKind(kind ErrorKind) AppErrOption {
	return func(ae *AppError) {
		ae.Kind = kind
	}
}

func SetMessage(msg string) AppErrOption {
	return func(ae *AppError) {
		ae.Message = msg
	}
}

func SetTitle(title string) AppErrOption {
	return func(ae *AppError) {
		ae.Title = title
	}
}

func SetErrOrigin(errOrigin string) AppErrOption {
	return func(ae *AppError) {
		ae.ErrOrigin = errOrigin
	}
}

func SetOverrideFlag(flag bool) AppErrOption {
	return func(ae *AppError) {
		ae.OverrideToDefault = flag
	}
}

func SetData(dataMap map[string]any) AppErrOption {
	return func(ae *AppError) {
		ae.Data = dataMap
	}
}

func WrapError(msg string, err error) error {
	ae, ok := IsCustErr(err)
	if ok {
		return ae.SetCustAppError(SetErr(errors.Wrap(ae.GetErr(), msg)))
	}
	err = errors.Wrap(err, msg)
	return DefInternalError.SetCustAppError(SetErr(err))
}

func IsCustErr(err error) (AppError, bool) {
	custErr, ok := err.(AppError)
	return custErr, ok
}
