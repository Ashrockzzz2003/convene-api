package literals

type contextKey string

const (
	DeviceID  = contextKey("Device-Id")
	ProxyIP   = contextKey("Proxy-Ip")
	UserAgent = contextKey("User-Agent")
	Location  = contextKey("Location")
	Longitude = contextKey("Longitude")
	Latitude  = contextKey("Latitude")
	PublicKey = contextKey("Public-Key")

	ReqBody        = contextKey("reqBody")
	HttpStatusCode = contextKey("HttpStatusCode")
	AdditionalInfo = contextKey("Additional_Info")
	ResponseBody   = contextKey("Response_Body")

	// Need to keep these as strings as they would be used as HTTP headers
	ContextKeyRequestID    = "x-request-id"
	ContextKeyTraceID      = "x-b3-traceid"
	ContextKeySpanID       = "x-b3-spanid"
	ContextKeyParentSpanID = "x-b3-parentspanid"
	ContextKeyTraceParent  = "traceparent"
)
