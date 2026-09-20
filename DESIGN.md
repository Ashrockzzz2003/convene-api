# Convene platform design

Convene is a Go API plus background workers for event operations (auth, hospitality, finance, and related domains). HTTP is the current edge. Services are written so they can also be called from workers.

Read this file for layout and layering. Read `AGENTS.md` before changing generated files or the database. Use the project skills in `.cursor/skills/` when adding an API or testing locally.

## Request path

```mermaid
flowchart LR
  client[Client] --> chi[Chi mux]
  chi --> mw[Middleware]
  mw --> ctrl[controller]
  ctrl --> svc[service]
  svc --> repo[datarepo]
  repo --> infra[infra]
  infra --> pg[PostgreSQL]
  infra --> redis[Redis]
  infra --> amqp[RabbitMQ]
  infra --> s3[RustFS]
```

1. `cmd/api` loads `config/api/config.toml`, builds infra, and calls `api.BootstrapApi`.
2. `internal/api/routeTree.gen.go` mounts each **enabled** service under `/api/v1/{name}`.
3. A service's `ConfigRouter` registers endpoints. Every service also gets `GET /health` from `internal/pkg/router`.
4. Controllers decode/validate HTTP, call a service, and write JSON through `internal/pkg/response`.
5. Services own business rules. Data repositories talk to Postgres, Redis, AMQP, and RustFS via `internal/infra`.

Do not skip the service layer. If there is no extra logic, the service still proxies the repository (`internal/service/README.md`).

## Root layout

| Path | Purpose |
| --- | --- |
| `cmd/` | Process entry points. `cmd/api` is the HTTP server. `cmd/notification`, `cmd/notification-skip`, and `cmd/event-transfer` are workers/utilities. |
| `internal/` | Application code. Not importable from outside this module. |
| `config/` | Runtime and generator inputs. API TOML, ACL YAML (`config/acl/`), approval policies (`config/approval/policies.yaml`), error YAML, worker configs. |
| `db/` | Desired Postgres schema (`pgschema/`) and Atlas migrations (`migrations/`). |
| `deployment/` | Compose files and image Dockerfiles. Default stack is `deployment/compose.yml`. |
| `devtools/` | Generators (`codegen/`), Just recipes, SQL helper scripts, product `PLAN.md`. |
| `docs/` | Human documentation site (Astro). Agents must not write here; use `.agents/` instead. |
| `justfile` | Thin entrypoint. Imports `devtools/recipes/*.just`. Run commands from the repo root. |
| `mise.toml` | Tool versions (Go, Just, Atlas, sqlc) and default local env URLs. |
| `sqlc.yaml` | sqlc config. Queries in `internal/infra/db/queries/`, output in `internal/infra/db/gen/`. |
| `atlas.hcl` | Atlas env `api`. Uses `DATABASE_URL` and `ATLAS_DEV_DATABASE_URL`. |
| `openapi.yaml` | Partial OpenAPI export from the Bruno collection. Not the source of routes. |
| `README.md` | How to run the project. |
| `AGENTS.md` | Agent rules for this repo. |
| `CONTEXT.md` | Domain glossary (session, org head, transportation, and so on). |
| `.github/` | CI. Currently GitLab sync. |
| `.agents/` | Agent scratch notes and handoffs. Not product docs. |
| `.air.api.toml` | Air hot-reload config. Stale (`cmd/server`); use `just api dev` instead. |

## `internal/` layers

| Path | Purpose |
| --- | --- |
| `internal/api/` | HTTP bootstrap and generated route tree. `bootstrap.go` mounts services and CORS. |
| `internal/controller/{service}/` | HTTP handlers and `ConfigRouter`. Mounted services include `auth`, `venue`, `event`, `staff`, `poster`, `procurement`, transport, accommodation, and related mounts. |
| `internal/service/{service}/` | Business logic. `NewService(store, log)` is required by the route generator. |
| `internal/approval/` | Shared multi-approval engine (not an HTTP mount). YAML policies + `approval_case` / `approval_assignee`. Domains call it from services. |
| `internal/datarepo/` | Persistence. `store.go` holds shared clients. `extensions.go` constructs per-domain repos. |
| `internal/models/` | Request/response types. Types used with `request.Validate` must implement `Validate() error`. |
| `internal/infra/` | Clients for Postgres (`db`), Redis (`kv`), RabbitMQ (`amqp`), RustFS (`rustfs`). |
| `internal/middleware/` | Recover, tracing, request logging, JSON content-type, CORS, auth. |
| `internal/pkg/` | Shared helpers: router, request/response, hashing, IDs, cookies. |
| `internal/custerr/` | Generated custom errors plus a few handwritten defaults. |
| `internal/literals/` | Log namespaces and user-facing failure strings. |
| `internal/logger/` | Zap logger. |

Placeholder datarepo interfaces remain for domains not yet enabled (`perms`, `finance` as a separate mount, `files`). Live domains are `ENABLED` in `config/api/config.toml` and mounted via `just routegen`.

## Multi-approval

Cross-cutting workflow for posters, procurements, and bills:

- Config: `config/approval/policies.yaml` (loaded at API boot next to the ACL catalog).
- Tables: `approval_case` + `approval_assignee` (`db/pgschema/approval.sql`). Domain tables do **not** own reviewer rows.
- Stages are ordered **org + role** combos (resolve org by slug or subject field such as `vertical_org_id`). Optional reviewers are chip-only.
- `skip_if_proposer_holds` skips a mandatory stage when the proposer already has that org+role.
- Engine: `internal/approval` — `OpenCase`, `RecordDecision`, `AddOptional`, `Enrich`. Domain services own status machines and flip resource status when the case completes.
## Reuse queries and repos

sqlc queries are **shared data access**, not per-endpoint copies. Handwritten SQL lives in `internal/infra/db/queries/` grouped by table or domain (`auth_identity.sql`, `session.sql`), never by HTTP handler.

Before adding a query:

1. Search `internal/infra/db/queries/` and existing `internal/datarepo/*` methods.
2. Reuse the sqlc function if it already returns the row. Two datarepo methods may call the same query and map different fields (login eligibility vs resend eligibility).
3. If an existing query is almost right, **widen it** (add a column or optional filter) instead of cloning the `SELECT`/`JOIN`.
4. Name queries after the data access (`GetUserIdentityByEmailForUpdate`), not the caller (`GetUserForPasswordLogin`).
5. Put shared Go construction (tokens, sessions, challenge rows) in one helper (`internal/service/{name}/service_helpers.go`), not in each handler.

Services call datarepo methods. Do not add a second SQL path from a new service that another repo already covers. If two domains need the same table, keep one query file and call it from both repos.

## How a public URL is formed

`config/api/config.toml`:

```toml
[routes]
prefix = "/api/v1"

[routes.services]
auth = "ENABLED"
devutil = "ENABLED"
events = "DISABLED"
```

- Key `auth` becomes path `/auth`.
- Enabled services are generated into `internal/api/routeTree.gen.go`.
- `DISABLED` services are omitted from the generated tree.
- `just routegen` (`go run ./devtools/codegen/routegen`) is the only way to update that file.

The generator assumes:

- package `internal/service/{name}` with `NewService(ds, log)`
- package `internal/controller/{name}` with `NewController(log, srv)` and `ConfigRouter()`

`GET {prefix}/{name}/health` is reserved. Do not register `/health` yourself.

JSON content-type middleware applies to **all** methods on a service, including GET. Local curls must send `Content-Type: application/json`.

## Generated files

Never edit these by hand:

| File | Command |
| --- | --- |
| `internal/api/routeTree.gen.go` | `just routegen` |
| `internal/custerr/*.gen.go` | `just errorgen` |
| `internal/infra/db/gen/*.go` | `sqlc generate` |
| `db/migrations/*` (new files) | `just newmig <name>` after editing `db/pgschema/` |

Error sources live in `config/errors/` (`err_kind.yaml`, `err_code_*.yaml`).

## Database change order

1. Edit `db/pgschema/*.sql` (desired schema).
2. Confirm with the user.
3. `just newmig describe_the_change` — requires Ariga Atlas on `PATH` (not the MongoDB `atlas` CLI).
4. Review SQL under `db/migrations/`.
5. `just migup` only after confirmation. Needs `DATABASE_URL` and `ATLAS_DEV_DATABASE_URL`.
6. If queries changed, update `internal/infra/db/queries/` (reuse first; see **Reuse queries and repos**) and run `sqlc generate`.

`sqlc.yaml` maps query SQL onto `internal/infra/db/gen`. After a schema move (for example email on `"user"` instead of `auth_identity`), regenerate sqlc or the compiled queries will not match the live database.

## Local runtime

Default Compose services in `deployment/compose.yml`: PostgreSQL 16, Redis 7, RabbitMQ, RustFS.

```sh
just podup
just migup
just api dev
```

`just api dev` builds `bin/api` and runs it with `APP_ID=convene-dev-api` and `ENVIRONMENT=dev`.

If host port `5432` is already taken, start Postgres on another port and point the API at it:

```sh
POSTGRES_PORT=5433 docker compose -f deployment/compose.yml up -d
DATABASE_URL='postgres://postgres:postgres@localhost:5433/convene?sslmode=disable' \
  ATLAS_DEV_DATABASE_URL='postgres://postgres:postgres@localhost:5433/convene-dev?sslmode=disable' \
  just migup
DATABASE_URL='postgres://postgres:postgres@localhost:5433/convene?sslmode=disable' \
  just api dev
```

`cmd/api` honors `DATABASE_URL` and other env overrides over `config/api/config.toml` (see `config/api/config.prod.toml` for Cloud Run). Production hosting: [deployment/README.md](deployment/README.md).

HTTP API collection: [IAmRiteshKoushik/convene-api-collection](https://github.com/IAmRiteshKoushik/convene-api-collection), environment `local` → `http://localhost:8080/api/v1`.

## Workers and extra stacks

| Piece | Role |
| --- | --- |
| `cmd/notification-skip` | Dev-only AMQP consumer (`just skipnotif`) |
| `cmd/notification` | Notification worker stub |
| `cmd/event-transfer` | Event-transfer stub |
| `deployment/logs.compose.yml` | Dozzle / log tail (`just logs`) |
| `deployment/build.compose.yml` | Jenkins + Nexus (`just ci`) |
| `deployment/traefik.compose.yml` | Traefik (`just traefic`) |
| `deployment/bao.compose.yml` | OpenBao dev (`just bao`) |

Those extra stacks are optional. Traefik's dashboard also uses port `8080`.
