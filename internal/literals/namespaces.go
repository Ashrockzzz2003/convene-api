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
	RouterAuth           Namespace = "router.auth"
	RouterPerms          Namespace = "router.perms"
	RouterDevutil        Namespace = "router.devutil"
	RouterProcurement    Namespace = "router.procurement"
	RouterFinance        Namespace = "router.finance"
	RouterVenue          Namespace = "router.venue"
	RouterStaffAllotment Namespace = "router.staffallotment"
	RouterStatusUpdate   Namespace = "router.statusupdate"
	RouterTransport      Namespace = "router.transport"
	RouterAccommodation  Namespace = "router.accommodation"
	RouterEvent          Namespace = "router.event"
	RouterStaff          Namespace = "router.staff"
	RouterUsers          Namespace = "router.users"
	RouterPoster         Namespace = "router.poster"
	RouterAppRelease     Namespace = "router.apprelease"
	RouterAIAction       Namespace = "router.aiaction"
)

const (
	ServiceAuth           Namespace = "service.auth"
	ServiceDevutil        Namespace = "service.devutil"
	ServicePerms          Namespace = "service.perms"
	ServiceProcurement    Namespace = "service.procurement"
	ServiceFinance        Namespace = "service.finance"
	ServiceAccommodation  Namespace = "service.accommodation"
	ServiceVenue          Namespace = "service.venue"
	ServiceStaffAllotment Namespace = "service.staffallotment"
	ServiceStatusUpdate   Namespace = "service.statusupdate"
	ServiceTransport      Namespace = "service.transport"
	ServiceEvent          Namespace = "service.event"
	ServiceStaff          Namespace = "service.staff"
	ServiceUsers          Namespace = "service.users"
	ServicePoster         Namespace = "service.poster"
	ServiceAppRelease     Namespace = "service.apprelease"
	ServiceAIAction       Namespace = "service.aiaction"
)

const (
	RepoAuth           Namespace = "datarepo.auth"
	RepoPerms          Namespace = "datarepo.perms"
	RepoDevutil        Namespace = "datarepo.devutil"
	RepoProcurement    Namespace = "datarepo.procurement"
	RepoFinance        Namespace = "datarepo.finance"
	RepoAccommodation  Namespace = "datarepo.accommodation"
	RepoVenue          Namespace = "datarepo.venue"
	RepoStaffAllotment Namespace = "datarepo.staffallotment"
	RepoStatusUpdate   Namespace = "datarepo.statusupdate"
	RepoTransport      Namespace = "datarepo.transport"
	RepoEvent          Namespace = "datarepo.event"
	RepoStaff          Namespace = "datarepo.staff"
	RepoPoster         Namespace = "datarepo.poster"
	RepoApproval       Namespace = "datarepo.approval"
	RepoAppRelease     Namespace = "datarepo.apprelease"
	RepoRegistration   Namespace = "datarepo.registration"
	RepoAIAction       Namespace = "datarepo.aiaction"
)

const (
	DBPostgres   Namespace = "db.postgres"
	DBRedis      Namespace = "db.redis"
	DBAerospike  Namespace = "db.aerospike"
	DBClickHouse Namespace = "db.clickhouse"
	DBAcmCompute Namespace = "db.acmcompute"
)
