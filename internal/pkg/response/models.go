package response

type (
	ErrRespOption func(*ErrResponse)
)

type H map[string]any

type ApiResponse struct {
	Data  any          `json:"data"`  // endpoint specific data object
	Error *ErrResponse `json:"error"` // list of error objects
}

type ErrResponse struct {
	Type        string         `json:"type,omitempty"`        // kind of error object
	Code        string         `json:"code,omitempty"`        // code to uniquely identify an error
	DevErr      string         `json:"devErr,omitempty"`      // dev error used for troubleshooting purposes, only send to UI in dev/pre-prod
	DevErrLog   string         `json:"-"`                     // dev error for logging, not for UI
	Description ErrDescription `json:"description,omitempty"` // specifics of error response
}

type ErrDescription struct {
	Type     string         `json:"type,omitempty"`     // identifier to decide how the error is to be displayed
	Severity string         `json:"severity,omitempty"` // severity of the error
	Title    string         `json:"title,omitempty"`    // title mapped to the message
	Message  string         `json:"message,omitempty"`  // actual human readable error message
	Data     map[string]any `json:"data,omitempty"`     // additional data of err, eg: retry attempts left
}

func SetSeverity(s string) ErrRespOption {
	return func(er *ErrResponse) {
		er.Description.Severity = s
	}
}

func SetType(t string) ErrRespOption {
	return func(er *ErrResponse) {
		er.Description.Type = t
	}
}
