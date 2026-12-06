package infra

import (
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/amqp"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/kv"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/rustfs"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Resource represents an infrastructure component with a managed lifecycle.
// These are started during application initialization and shutdown in the
// reverse order during application termination.
type Resource interface {
	Shutdown() error
}

// Infra contains the infrastructure dependencies required by the application.
type Infra struct {
	// resources trakcs infrastructure components that require orderly shutdown.
	resources []Resource

	DB     *pgxpool.Pool
	KV     *kv.Client
	AMQP   *amqp.Client
	RustFS *rustfs.Client

	// Stream  cdc.Config
	// Storage storage.Config
	// Audit   audit.Config
}

// setCleanup registers a resource to participate in application shutdown.
func (i *Infra) setCleanup(r Resource) {
	i.resources = append(i.resources, r)
}

type resourceFunc func() error

func (f resourceFunc) Shutdown() error {
	return f()
}

// Shutdown gracefully shuts down all registered resources in reverse order.
// Shutdown continues even if a resource returns an error, and the first error
// encountered is returned to the caller.
func (i *Infra) Shutdown() error {
	var firstError error

	// Closing in the reverse order of setup
	for idx := len(i.resources) - 1; idx >= 0; idx-- {
		if err := i.resources[idx].Shutdown(); err != nil && firstError == nil {
			firstError = err
		}
	}
	return firstError
}
