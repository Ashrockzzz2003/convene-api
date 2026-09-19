package statushttp

import (
	"context"
	"net/http"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
)

func (c *Controller) CheckRustFSStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if _, err := c.srv.GetRustFSStatus(ctx); err != nil {
		c.resp.HTTPFail(r, w, "RustFS unreachable", err)
		return
	}

	c.resp.HTTPSuccess(r, w, http.StatusOK, response.H{
		"status": "rustfs is alive!",
	})
}
