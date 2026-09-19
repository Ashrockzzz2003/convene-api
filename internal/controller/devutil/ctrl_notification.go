package statushttp

import (
	"errors"
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	devutilmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/devutil"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/request"
	devutilservice "github.com/IAmRiteshKoushik/convene-platform/internal/service/devutil"
)

func (c *Controller) AddNotification(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	req, err := request.Validate[*devutilmodels.NotificationRequest](w, r, ctx, c.log, c.resp)
	if err != nil {
		return
	}

	resp, err := c.srv.PublishNotification(ctx, *req)
	if err != nil {
		if errors.Is(err, devutilservice.ErrNotificationQueueUnavailable) {
			c.resp.HTTPFail(r, w, "notification queue unavailable", custerr.NewBasicAppError("", custerr.ERR_KIND_SERVICE_UNAVAILABLE).SetCustAppError(custerr.SetErr(err)))
			return
		}

		c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
		return
	}

	c.resp.HTTPSuccess(r, w, http.StatusAccepted, resp)
}
