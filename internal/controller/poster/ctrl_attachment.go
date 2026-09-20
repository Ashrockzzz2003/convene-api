package poster

import (
	"bytes"
	"io"
	"net/http"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/poster"
	"github.com/go-chi/chi/v5"
)

const maxAttachmentBytes = 25 << 20 // 25 MiB

func (c *Controller) uploadAttachment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	principal, ok := middleware.RequirePrincipal(w, r, c.resp)
	if !ok {
		return
	}
	id, err := models.ParsePosterID(chi.URLParam(r, "id"))
	if err != nil {
		c.resp.HTTPFail(r, w, err.Error(),
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return
	}

	if err := r.ParseMultipartForm(maxAttachmentBytes); err != nil {
		c.resp.HTTPFail(r, w, "invalid multipart form",
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		c.resp.HTTPFail(r, w, "file is required",
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return
	}
	defer file.Close()

	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" && header != nil {
		name = header.Filename
	}
	kind := strings.TrimSpace(r.FormValue("kind"))
	if kind == "" {
		kind = models.AttachmentImage
	}
	var dimensions *string
	if d := strings.TrimSpace(r.FormValue("dimensions")); d != "" {
		dimensions = &d
	}
	contentType := header.Header.Get("Content-Type")
	size := header.Size
	if size <= 0 {
		// Fall back to reading — FormFile Size may be -1 for some clients.
		size = 0
	}

	// Bound read for safety when Size is unknown.
	limited := io.LimitReader(file, maxAttachmentBytes+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq,
			custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err)))
		return
	}
	if int64(len(body)) > maxAttachmentBytes {
		c.resp.HTTPFail(r, w, "file too large",
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return
	}
	if size == 0 {
		size = int64(len(body))
	}

	resp, err := c.srv.UploadAttachment(ctx, principal, id, name, kind, contentType, size, dimensions, bytes.NewReader(body))
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusCreated, resp)
}

func (c *Controller) getAttachmentDownload(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	principal, ok := middleware.RequirePrincipal(w, r, c.resp)
	if !ok {
		return
	}
	id, err := models.ParsePosterID(chi.URLParam(r, "id"))
	if err != nil {
		c.resp.HTTPFail(r, w, err.Error(),
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return
	}
	attachmentID, err := models.ParseAttachmentID(chi.URLParam(r, "attachmentId"))
	if err != nil {
		c.resp.HTTPFail(r, w, err.Error(),
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return
	}
	resp, err := c.srv.GetAttachmentDownload(ctx, principal, id, attachmentID)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusOK, resp)
}
