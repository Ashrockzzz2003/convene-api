package statushttp

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/devutil"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
)

func (c *Controller) UploadRustFSWithPresignedPut(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	req, err := request.Validate[models.RustFSUploadProbeRequest](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}

	result, err := c.srv.UploadRustFSWithPresignedPut(ctx, *req)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusCreated, result)
}
