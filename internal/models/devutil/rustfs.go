package devutilmodels

import (
	"net/http"
	"time"

	v "github.com/go-ozzo/ozzo-validation/v4"
)

type RustFSPresignedPutRequest struct {
	ContentType string `json:"content_type"`
	ObjectKey   string `json:"object_key"`
}

type RustFSPresignedPutResponse struct {
	ExpiresAt time.Time   `json:"expires_at"`
	Headers   http.Header `json:"headers"`
	Method    string      `json:"method"`
	URL       string      `json:"url"`
}

type RustFSUploadProbeRequest struct {
	Content     string `json:"content"`
	ContentType string `json:"content_type"`
	ObjectKey   string `json:"object_key"`
}

type RustFSUploadProbeResponse struct {
	ExpiresAt time.Time `json:"expires_at"`
	Method    string    `json:"method"`
	ObjectKey string    `json:"object_key"`
	URL       string    `json:"url"`
}

func (r RustFSPresignedPutRequest) Validate() error {
	return v.ValidateStruct(
		&r,
		v.Field(&r.ObjectKey, v.Required.Error("object key is required")),
		v.Field(&r.ContentType, v.Required.Error("content type is required")),
	)
}

func (r RustFSUploadProbeRequest) Validate() error {
	return v.ValidateStruct(
		&r,
		v.Field(&r.ObjectKey, v.Required.Error("object key is required")),
		v.Field(&r.ContentType, v.Required.Error("content type is required")),
		v.Field(&r.Content, v.Required.Error("content is required")),
	)
}
