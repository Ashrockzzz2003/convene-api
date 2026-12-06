package infra

import (
	"context"
	"fmt"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

type builder struct {
	infra *Infra
	err   error
	log   *logger.Logger
}

func New(log *logger.Logger) *builder {
	return &builder{
		infra: &Infra{},
		log:   log,
	}
}

func (b *builder) Build() (*Infra, error) {
	if b.err != nil {
		b.log.Error(context.Background(), "infra builder failed", logger.Err(b.err))
		return nil, fmt.Errorf("infra builder error: %w", b.err)
	}
	return b.infra, nil
}
