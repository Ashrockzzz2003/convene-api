package poster

import (
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/poster"
)

type Controller struct {
	Router *router.ServiceRouter
	log    *logger.Logger
	resp   *response.Response
	srv    poster.Service
}

func NewController(log *logger.Logger, srv poster.Service) *Controller {
	return &Controller{
		resp: response.NewResponse(log),
		srv:  srv,
		log:  log,
	}
}
