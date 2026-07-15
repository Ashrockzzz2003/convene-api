package literals

// These namespaces come in handy when creating child loggers at service and
// repository levels. Can also be used elsewhere if there is a need.

type Namespace string

const (
	MiddlewareAuth  Namespace = "mw.auth"
	MiddlewareCORS  Namespace = "mw.cors"
	MiddlewarePanic Namespace = "mw.panic"
)

const (
	ServiceAuth          Namespace = "service.auth"
	ServicePerms         Namespace = "service.perms"
	ServiceProcurement   Namespace = "service.procurement"
	ServiceFinance       Namespace = "service.finance"
	ServiceAccommodation Namespace = "service.accommodation"
	ServiceVenue         Namespace = "service.venue"
)

const (
	RepoAuth          Namespace = "datarepo.auth"
	RepoPerms         Namespace = "datarepo.perms"
	RepoProcurement   Namespace = "datarepo.procurement"
	RepoFinance       Namespace = "datarepo.finance"
	RepoAccommodation Namespace = "datarepo.accommodation"
	RepoVenue         Namespace = "datarepo.venue"
)

const (
	DBPostgres   Namespace = "db.postgres"
	DBRedis      Namespace = "db.redis"
	DBAerospike  Namespace = "db.aerospike"
	DBClickHouse Namespace = "db.clickhouse"
)
