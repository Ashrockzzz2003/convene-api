package auth

import (
	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

type serviceImpl struct {
	store *datarepo.DataStore
	log   *logger.Logger
}

func NewService(store *datarepo.DataStore, log *logger.Logger) Service {
	return &serviceImpl{
		store: store,
		log:   log.Named(literals.ServiceStatus),
	}
}
