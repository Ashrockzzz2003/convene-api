package uuidutils

import "github.com/google/uuid"

// Keeping UUID generation within the application code instead of letting the
// DB generate them to have the following upsides:
//   - IDs can be generated to attach to logs, traces, event messages,
//     cache keys, file paths, or URLs
//   - Generate parent and child relationships within Go code and insert them
//     in a single batch transaction without waiting for DB defaults in a
//     multi-step transaction mixing DB calls and application logic.
//   - Reuse the same generated ID when as insert or request is retried to
//     making idempotency easier.
//   - As UUID generation does not depend on database, insertions in
//     postgres, redis, rabbitmq is consistent :)
//   - By default uuid-ossp in Postgres generates v4 and it does not have
//     support for v7 generation. Installing a separate extension manually
//     becomes a site of human error for both local container-based workflows
//     as well as running DBs on k3s.
func NewUUID() uuid.UUID {
	return uuid.Must(uuid.NewV7())
}
