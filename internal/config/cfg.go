package config

import "time"

// This package defines the abstract configuration contracts for the applications
// infrastucture layer.
//
// The design philosophy is as follows:
// 1. We leverage Go's implicit interfaces to decouple application bootstrapping
// 		from third-party specific implementations.
// 2. There is seamless transitioning between providers without changing
// 		core initialization logic. Redis to Aerospike, Postgres to MySQL, etc.

type DbConfig interface {
	IsEnabled() bool
	GetDSN() string
}

type StorageConfig interface {
	IsEnabled() bool
	GetEndpoint() string
}

type CacheConfig interface {
	IsEnabled() bool
	GetDSN() string
	GetTimeout() time.Duration
}
