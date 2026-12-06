package staffallotment

import (
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/staffallotment"
)

type Controller struct {
	Router *router.ServiceRouter
	log    *logger.Logger
	resp   *response.Response
	srv    staffallotment.Service
}

func NewController(log *logger.Logger, srv staffallotment.Service) *Controller {
	return &Controller{
		resp: response.NewResponse(log),
		srv:  srv,
		log:  log,
	}
}
