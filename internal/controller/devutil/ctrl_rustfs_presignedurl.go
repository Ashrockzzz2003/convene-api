package statushttp

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/devutil"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
)

func (c *Controller) CreateRustFSPresignedPut(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	req, err := request.Validate[models.RustFSPresignedPutRequest](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}

	result, err := c.srv.GetRustFSPresignedPut(ctx, *req)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusOK, result)
}
