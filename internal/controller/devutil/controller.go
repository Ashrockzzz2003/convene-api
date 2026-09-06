package statushttp

import (
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/devutil"
)

type Controller struct {
	response *response.Response
	srv      *devutil.Service
	logger   *logger.Logger
}

func NewController(log *logger.Logger, srv *devutil.Service, resp *response.Response) *Controller {
	return &Controller{
		response: resp,
		srv:      srv,
		logger:   log,
	}
}
