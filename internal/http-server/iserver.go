package server

import "context"

// The server lifecycle interface, written small on purpose so that tests can
// stub it out without requiring to pull in go-chi's internals
type Server interface {
	Start() error
	Stop(ctx context.Context) error
	Close() error
}
