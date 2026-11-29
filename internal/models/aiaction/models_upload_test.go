package aiactionmodels

import (
	"encoding/base64"
	"net/url"
	"strings"
	"testing"
)

func TestCreateUploadRequestValidate(t *testing.T) {
	t.Parallel()

	png := base64.StdEncoding.EncodeToString([]byte("fake-png-bytes"))
	valid := func() *CreateUploadRequest {
		return &CreateUploadRequest{
			ThreadID:    "thread-1",
			Name:        "ticket.png",
			ContentType: "image/png",
			Data:        png,
		}
	}

	t.Run("ok", func(t *testing.T) {
		req := valid()
		if err := req.Validate(); err != nil {
			t.Fatal(err)
		}
		if string(req.Bytes) != "fake-png-bytes" {
			t.Fatalf("bytes = %q", req.Bytes)
		}
		if req.Data != "" {
			t.Fatal("data should be cleared after decode")
		}
	})

	t.Run("normalizes jpeg alias", func(t *testing.T) {
		req := valid()
		req.ContentType = "image/jpg"
		if err := req.Validate(); err != nil {
			t.Fatal(err)
		}
		if req.ContentType != "image/jpeg" {
			t.Fatalf("content_type = %q", req.ContentType)
		}
	})

	t.Run("rejects csv", func(t *testing.T) {
		req := valid()
		req.ContentType = "text/csv"
		if err := req.Validate(); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("rejects empty thread", func(t *testing.T) {
		req := valid()
		req.ThreadID = " "
		if err := req.Validate(); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("rejects oversize", func(t *testing.T) {
		req := valid()
		req.Data = base64.StdEncoding.EncodeToString(make([]byte, maxUploadBytes+1))
		if err := req.Validate(); err == nil || !strings.Contains(err.Error(), "4 MiB") {
			t.Fatalf("got %v", err)
		}
	})
}

func TestParseListUploadsQuery(t *testing.T) {
	t.Parallel()
	_, err := ParseListUploadsQuery(url.Values{})
	if err == nil {
		t.Fatal("expected thread_id error")
	}
	q, err := ParseListUploadsQuery(url.Values{"thread_id": {"abc"}})
	if err != nil {
		t.Fatal(err)
	}
	if q.ThreadID != "abc" {
		t.Fatalf("thread_id = %q", q.ThreadID)
	}
}
