// This file contains the builder methods for registering infrastructure
// resources with the Infra container.
//
// Each WithX methods constructs the corresponding infrastructure client,
// attaches it to the Infra instance, and registers it for orderly shutdown.
// Initialization errors are accumulated in the builder, allowing callers to
// fluently chain resource registrations before invoking Build()
package infra

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/db"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv"
)

func (b *builder) WithDB(cfg db.Config) *builder {
	if b.err != nil {
		return b
	}

	client, err := db.New(context.Background(), cfg)
	if err != nil {
		b.err = err
		return b
	}

	b.infra.DB = client
	b.infra.setCleanup(client)

	return b
}

func (b *builder) WithKV(cfg kv.Config) *builder {
	if b.err != nil {
		return b
	}

	client, err := kv.New(context.Background(), cfg)
	if err != nil {
		b.err = err
		return b
	}

	b.infra.KV = client
	b.infra.setCleanup(client)

	return b
}
