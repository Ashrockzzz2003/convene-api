package regex

import (
	"encoding/json"
	"regexp"
)

var ipRegex = regexp.MustCompile(`(\d{1,3}\.){3}\d{1,3}`)

func MaskIps(devErr any) any {
	switch v := devErr.(type) {
	case string:
		str := v
		str = ipRegex.ReplaceAllString(str, "****")
		return str
	case error:
		str := v.Error()
		str = ipRegex.ReplaceAllString(str, "****")
		return str
	default:
		if b, err := json.Marshal(v); err == nil {
			return ipRegex.ReplaceAllLiteralString(string(b), "****")
		}
	}
	return devErr
}
