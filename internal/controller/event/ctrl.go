package event

import (
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/event"
)

type Controller struct {
	Router *router.ServiceRouter
	log    *logger.Logger
	resp   *response.Response
	srv    event.Service
}

func NewController(log *logger.Logger, srv event.Service) *Controller {
	return &Controller{
		resp: response.NewResponse(log),
		srv:  srv,
		log:  log,
	}
}
