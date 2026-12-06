package appreleasemodels

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	v "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

const (
	PlatformAndroid = "android"
	PlatformIOS     = "ios"
)

type AppReleaseDTO struct {
	Platform                 string    `json:"platform"`
	LatestVersionCode        int32     `json:"latest_version_code"`
	LatestVersionName        string    `json:"latest_version_name"`
	MinSupportedVersionCode  int32     `json:"min_supported_version_code"`
	DownloadURL              string    `json:"download_url"`
	Message                  *string   `json:"message,omitempty"`
	UpdatedAt                time.Time `json:"updated_at"`
}

type CheckUpdateQuery struct {
	Platform    string
	VersionCode int32
}

type CheckUpdateResponse struct {
	UpdateAvailable   bool    `json:"update_available"`
	ForceUpdate       bool    `json:"force_update"`
	LatestVersionCode int32   `json:"latest_version_code"`
	LatestVersionName string  `json:"latest_version_name"`
	DownloadURL       string  `json:"download_url"`
	Message           *string `json:"message,omitempty"`
}

type UpsertAppReleaseRequest struct {
	Platform                string  `json:"platform"`
	LatestVersionCode       int32   `json:"latest_version_code"`
	LatestVersionName       string  `json:"latest_version_name"`
	MinSupportedVersionCode int32   `json:"min_supported_version_code"`
	DownloadURL             string  `json:"download_url"`
	Message                 *string `json:"message,omitempty"`
}

func (r *UpsertAppReleaseRequest) Validate() error {
	return v.ValidateStruct(r,
		v.Field(&r.Platform, v.Required, v.In(PlatformAndroid, PlatformIOS)),
		v.Field(&r.LatestVersionCode, v.Required, v.Min(1)),
		v.Field(&r.LatestVersionName, v.Required, v.Length(1, 64)),
		v.Field(&r.MinSupportedVersionCode, v.Required, v.Min(1)),
		v.Field(&r.DownloadURL, v.Required, is.URL, v.Length(1, 2048)),
		v.Field(&r.Message, v.NilOrNotEmpty, v.Length(1, 2000)),
	)
}

func ParseCheckUpdateQuery(q url.Values) (CheckUpdateQuery, error) {
	platform := strings.ToLower(strings.TrimSpace(q.Get("platform")))
	if platform != PlatformAndroid && platform != PlatformIOS {
		return CheckUpdateQuery{}, fmt.Errorf("platform must be android or ios")
	}
	raw := strings.TrimSpace(q.Get("version_code"))
	if raw == "" {
		return CheckUpdateQuery{}, fmt.Errorf("version_code is required")
	}
	code, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || code < 1 {
		return CheckUpdateQuery{}, fmt.Errorf("version_code must be a positive integer")
	}
	return CheckUpdateQuery{Platform: platform, VersionCode: int32(code)}, nil
}
