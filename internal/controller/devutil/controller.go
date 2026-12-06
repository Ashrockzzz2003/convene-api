package statushttp

import (
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/devutil"
)

type Controller struct {
	Router *router.ServiceRouter
	resp   *response.Response
	srv    devutil.Service
	log    *logger.Logger
}

func NewController(log *logger.Logger, srv devutil.Service) *Controller {
	return &Controller{
		resp: response.NewResponse(log),
		srv:  srv,
		log:  log,
	}
}
