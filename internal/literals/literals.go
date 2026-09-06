package literals

type contextKey string
type ContentType string

const (
	DeviceID  = contextKey("Device-Id")
	ProxyIP   = contextKey("Proxy-Ip")
	UserAgent = contextKey("User-Agent")
	Location  = contextKey("Location")
	Longitude = contextKey("Longitude")
	Latitude  = contextKey("Latitude")
	PublicKey = contextKey("Public-Key")

	// Need to keep these as strings as they would be used as HTTP headers
	ContextKeyRequestID    = "x-request-id"
	ContextKeyTraceID      = "x-b3-traceid"
	ContextKeySpanID       = "x-b3-spanid"
	ContextKeyParentSpanID = "x-b3-parentspanid"
	ContextKeyTraceParent  = "traceparent"
)

// content type literals
const (
	JsonContent     ContentType = "application/json"
	FormContent     ContentType = "multipart/form-data"
	DateLayout                  = "2006-01-02"
	TimestampFormat             = "02-01-2006 15:04:05"
)

// log message literals
const (
	InvalidTrace       = "Trace ID is not valid"
	UnsupposrtedPubKey = "public key incompatible"
)

// error field literals
const (
	Error          = "error"
	UiErrorMessage = "uiErrorMessage"
	ErrorCode      = "code"
	ErrDescription = "message"
)

const (
	Success    = "SUCCESS"
	Failure    = "FAILURE"
	PENDING    = "PENDING"
	Rejected   = "REJECTED"
	InProgress = "INPROGRESS"
)
