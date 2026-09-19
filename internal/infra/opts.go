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
	"fmt"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/amqp"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/db"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/rustfs"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

func (b *builder) WithAMQP(cfg amqp.Config) *builder {
	if b.err != nil {
		b.log.Error(context.Background(), "halting AMQP init due to existing error", logger.Err(b.err))
		return b
	}

	client, err := amqp.New(context.Background(), cfg, b.log)
	if err != nil {
		b.err = fmt.Errorf("AMQP error: %w", err)
		return b
	}

	b.infra.AMQP = client
	if client != nil {
		b.infra.setCleanup(client)
	}

	return b
}

func (b *builder) WithDB(cfg db.Config) *builder {
	if b.err != nil {
		b.log.Error(context.Background(), "halting db init due to existing error", logger.Err(b.err))
		return b
	}

	pool, err := db.New(context.Background(), cfg, b.log)
	if err != nil {
		b.err = fmt.Errorf("db error: %w", err)
		return b
	}

	b.infra.DB = pool
	b.infra.setCleanup(resourceFunc(func() error {
		pool.Close()
		return nil
	}))

	return b
}

func (b *builder) WithKV(cfg kv.Config) *builder {
	if b.err != nil {
		b.log.Error(context.Background(), "halting kv init due to existing error", logger.Err(b.err))
		return b
	}

	client, err := kv.New(context.Background(), cfg, b.log)
	if err != nil {
		b.err = fmt.Errorf("kv error: %w", err)
		return b
	}

	b.infra.KV = client
	b.infra.setCleanup(client)

	return b
}

func (b *builder) WithRustFS(cfg rustfs.Config) *builder {
	if b.err != nil {
		b.log.Error(context.Background(), "halting RustFS init due to existing error", logger.Err(b.err))
		return b
	}

	client, err := rustfs.New(context.Background(), cfg, b.log)
	if err != nil {
		b.err = fmt.Errorf("rustfs error: %w", err)
		return b
	}

	b.infra.RustFS = client
	if client != nil {
		b.infra.setCleanup(client)
	}

	return b
}
