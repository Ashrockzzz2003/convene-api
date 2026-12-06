package literals

type ContentType string

const (
	JsonContent     ContentType = "application/json"
	XmlContent      ContentType = "application/xml"
	FormContent     ContentType = "multipart/form-data"
	DateLayout                  = "2006-01-02"
	TimestampFormat             = "02-01-2006 15:04:05"
)

const (
	HeaderErrorCode = "error-code"
)

const DefJsonErrResponse = `{
	"error": {
		"type": "ERR_KIND_INTERNAL",
		"code": "ERR_CODE_DEF_INTERNAL",
		"devErr": "error marshalling the response",
		"description": {
			"type": "ALERT"	,
			"severity": "FAIL"	,
			"title": "Oops.."	,
			"message": "Please try again after sometime!!"	
		}
	}
}`
