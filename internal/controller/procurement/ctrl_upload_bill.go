package procurement

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
	"github.com/go-chi/chi/v5"
)

const maxBillBytes = 25 << 20 // 25 MiB

func (c *Controller) uploadBill(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	principal, ok := middleware.RequirePrincipal(w, r, c.resp)
	if !ok {
		return
	}
	id, err := models.ParseProcurementID(chi.URLParam(r, "id"))
	if err != nil {
		c.resp.HTTPFail(r, w, err.Error(),
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return
	}

	if err := r.ParseMultipartForm(maxBillBytes); err != nil {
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

	fileName := ""
	if header != nil {
		fileName = header.Filename
	}
	fileType := ""
	if header != nil {
		fileType = header.Header.Get("Content-Type")
	}

	var amountCents *int64
	rawAmount := strings.TrimSpace(r.FormValue("amount_cents"))
	if rawAmount == "" {
		rawAmount = strings.TrimSpace(r.URL.Query().Get("amount_cents"))
	}
	if rawAmount != "" {
		parsed, err := strconv.ParseInt(rawAmount, 10, 64)
		if err != nil {
			c.resp.HTTPFail(r, w, "invalid amount_cents",
				custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
			return
		}
		amountCents = &parsed
	}

	body, err := io.ReadAll(io.LimitReader(file, maxBillBytes+1))
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq,
			custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err)))
		return
	}
	if int64(len(body)) > maxBillBytes {
		c.resp.HTTPFail(r, w, "file too large",
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return
	}

	resp, err := c.srv.UploadBill(ctx, principal, id, fileName, fileType, amountCents, body)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusCreated, resp)
}
