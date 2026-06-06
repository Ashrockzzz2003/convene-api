package registry

import "errors"

type Subsystem string

const (
	SubsystemDB          Subsystem = "database_oltp" // pg_duckdb disabled
	SubsystemAnalytics   Subsystem = "database_olap" // pg_duckdb enabled
	SubsystemCache       Subsystem = "cache"
	SubsystemRatelimiter Subsystem = "ratelimiter"
	SubsystemStorage     Subsystem = "file_storage"
)

var ErrSubsystemNotFound = errors.New("requested subsystem health checker not found")
