package auth

import (
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/response"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
)

type Controller struct {
	router *router.ServiceRouter
	log    *logger.Logger
	resp   *response.Response
	srv    auth.Service
}

type ControllerInit struct {
}

func NewController(log *logger.Logger, srv auth.Service, resp *response.Response) *Controller {
	return &Controller{
		resp: resp,
		srv:  srv,
		log:  log,
	}
}
