package aiaction

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/aiaction"
)

func (c *Controller) decodeDecision(w http.ResponseWriter, r *http.Request) (models.DecisionRequest, bool) {
	var req models.DecisionRequest
	if r.Body == nil {
		return req, true
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 16*1024))
	if err != nil {
		c.resp.HTTPFail(r, w, "failed to read request body",
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return req, false
	}
	if len(raw) == 0 {
		return req, true
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		c.resp.HTTPFail(r, w, "invalid json body",
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return req, false
	}
	if err := req.Validate(); err != nil {
		c.resp.HTTPFail(r, w, err.Error(),
			custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
		return req, false
	}
	return req, true
}
