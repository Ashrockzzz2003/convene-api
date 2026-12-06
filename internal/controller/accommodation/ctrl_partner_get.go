package accommodation

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) partnerGetAllocation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	allotID, err := models.ParseAllotmentID(chi.URLParam(r, "id"))
	if err != nil {
		c.resp.HTTPFail(r, w, err.Error(),
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return
	}
	resp, err := c.srv.PartnerGetAllocation(ctx, allotID)
	if err != nil {
		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}
	c.resp.HTTPSuccess(r, w, http.StatusOK, resp)
}
