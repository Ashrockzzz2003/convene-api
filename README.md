# Convene

The floor plan for a conference that is already in motion.

Halls open. Rooms get held. Cabs pick up a second leg. Posters pass review. The registration desk stamps who walked in and who collected a kit. **Convene** is the API those desks share: one login, one permission catalog, one Postgres.

Staff work inside a vertical. Guests see their own requests. A partner system can hold a bed until payment. An agent can read the floor; writes it is allowed to propose wait for a person to approve them.

| | |
| --- | --- |
| API | [convene-api](https://github.com/Ashrockzzz2003/convene-api) |
| Web app | [convene-studio](https://github.com/Ashrockzzz2003/convene-studio) |
| Android | [convene-android](https://github.com/Ashrockzzz2003/convene-android) |
| iOS | [convene-ios](https://github.com/Ashrockzzz2003/convene-ios) |

The staff app opens on the hub. One list of venues, and a rail for every desk.

![Convene Studio hub. Venues for the conference, with desks for transport, stay, finance, design, and registrations.](assets/convene-hub.png)

## Desks

| Desk | What it keeps |
| --- | --- |
| **People** | Sessions, organizations, roles, the staff directory |
| **Hall** | Venues, events, entry, live status |
| **Stay** | Room pools, allotments, partner holds |
| **Transport** | Requests, passengers, two-leg trips |
| **Finance** | Procurements, bills, shared approvals |
| **Design** | Posters and versioned bill documents |
| **Registration** | Cached ACM roster: affiliation, papers, mentees, present, kit, revenue |

Permissions live in [`config/acl/roles.yaml`](config/acl/roles.yaml). A vertical admin acts only inside their organization. Platform administrators pass the catalog. On registration, reading the roster and stamping present or kit are separate grants.

Posters, procurements, and bills share one approval engine ([`config/approval/policies.yaml`](config/approval/policies.yaml)). Stages are ordered organization-and-role pairs. The resource changes status when the case completes.

## The stack

```mermaid
flowchart LR
  client[Studio, partner, MCP] --> api[Go API]
  api --> pg[(PostgreSQL)]
  api --> redis[(Redis)]
  api --> mq[RabbitMQ]
  api --> s3[RustFS or Neon storage]
```

A request hits [Chi](https://github.com/go-chi/chi), runs middleware, then moves controller, service, data repository, infrastructure. Services own the rules. Repositories own SQL, Redis, the queue, and object storage. Layout and layering: [DESIGN.md](DESIGN.md).

| Piece | Where |
| --- | --- |
| HTTP server | `cmd/api`, port `8080` |
| Workers | `cmd/notification`, `cmd/notification-skip`, `cmd/event-transfer` |
| Routes | [`config/api/config.toml`](config/api/config.toml), then `just routegen` |
| Schema | [`db/pgschema/`](db/pgschema/) into Atlas files in [`db/migrations/`](db/migrations/) |
| Queries | [`internal/infra/db/queries/`](internal/infra/db/queries/), then `sqlc generate` |
| Errors | [`config/errors/`](config/errors/), then `just errorgen` |
| Agent surface | `cmd/mcp`, streamable HTTP at `/mcp` |

Public routes sit under `/api/v1`. Send `Content-Type: application/json` on every call, including `GET`.

Generated files carry a `DO NOT EDIT` header. Regenerate `internal/api/routeTree.gen.go`, `internal/custerr/*.gen.go`, and `internal/infra/db/gen/`. Leave those trees alone by hand.

## Run it

Install [Git](https://git-scm.com/), [mise](https://mise.jdx.dev/), and [Podman](https://podman.io/) or [Docker](https://www.docker.com/) with the machine running. [`mise.toml`](mise.toml) installs Go 1.27, Just, Atlas, and sqlc. When both container engines exist, Just picks Podman.

```bash
git clone https://github.com/Ashrockzzz2003/convene-api.git
cd convene-api
mise install
eval "$(mise activate zsh)"   # bash: eval "$(mise activate bash)"
just podup
just migup
just api dev
```

Leave that process up. In another shell:

```bash
curl --fail -H 'Content-Type: application/json' http://localhost:8080/api/v1/devutil/health
curl --fail -H 'Content-Type: application/json' http://localhost:8080/api/v1/devutil/db-health
curl --fail -H 'Content-Type: application/json' http://localhost:8080/api/v1/devutil/kv-health
```

HTTP 200 means that check passed. Stop the API with Ctrl-C. Stop the containers and keep their data:

```bash
just poddown
```

The checked-in defaults need no `.env`. If you change a Compose port or the Postgres password, put the same URLs in `mise.toml` and `config/api/config.toml`.

The HTTP collection is [convene-api-collection](https://github.com/IAmRiteshKoushik/convene-api-collection). Its `local` environment points at `http://localhost:8080/api/v1`.

### A floor with people on it

```bash
just reset-demo    # empty the app tables; recreate admin@gmail.com and the ACL orgs
just seed-demo     # POST demo rows; pin passwords to acmamrita
```

`reset-demo` targets local Postgres or Cloud Run dev. It refuses prod.

### What `just podup` starts

| Service | Address | Defaults |
| --- | --- | --- |
| API | `http://localhost:8080` | |
| PostgreSQL 16 | `localhost:5432` | user `postgres`, password `postgres`; databases `convene` and `convene-dev` |
| Redis 7 | `localhost:6379` | |
| RabbitMQ | `localhost:5672`, UI [`localhost:15672`](http://localhost:15672) | user `convene`, password `convene` |
| RustFS | S3 `http://localhost:9000`, console [`:9001`](http://localhost:9001) | `rustfsadmin` / `rustfsadmin` |

Named volumes survive `poddown`. The init script creates `convene-dev` on a fresh Postgres volume.

## Commands

`just help` lists the rest.

| Command | Does |
| --- | --- |
| `just podup` / `just poddown` | Start or stop Postgres, Redis, RabbitMQ, and RustFS |
| `just api dev` | Build and run with `ENVIRONMENT=dev` |
| `just build-api` | Write `bin/api` |
| `just migstat` | Show migration status |
| `just migup` / `just migdown` | Apply or revert migrations |
| `just newmig <name>` | Turn `db/pgschema/` into a new migration |
| `just routegen` / `just errorgen` | Regenerate routes and errors |
| `sqlc generate` | Regenerate query code |
| `just mcp` | MCP at `http://127.0.0.1:8090/mcp`, calling the local API |
| `go test ./...` | Run the test suite |

### Change the schema

Edit [`db/pgschema/`](db/pgschema/) first.

```bash
just newmig describe_the_change
# Read the new SQL in db/migrations/ before applying it.
just migup
sqlc generate
go test ./...
```

Read the generated SQL before `just migup` on a shared database. `migup` and `migdown` change database state.

## Ship

Production is Cloud Run plus Neon. Service names and URLs stay in gitignored env files. Steps: [deployment/README.md](deployment/README.md).

```bash
just migup-dev && just api-deploy-dev
just migup-prod && just api-deploy-prod
```

`just api-deploy` asks you to pick `-dev` or `-prod`.

## An agent on the same API

`POST /mcp` speaks streamable HTTP. Reads run as the signed-in person: `Authorization: Bearer` plus the `convene_session` cookie value. A write becomes a pending `ai_action` and runs once after that person approves it in Convene Studio. Registration and accommodation mutations stay off this surface. Point a client at your own origin: [mcp/README.md](mcp/README.md).

## If it will not start

- **A mise tool is missing.** From the repo root: `mise ls --current`, then `eval "$(mise activate zsh)"`.
- **Containers stay down.** `just --evaluate compose_runtime`, then `podman ps` or `docker ps`. Ports `5432`, `5672`, `6379`, `9000`, `9001`, and `8080` need to be free.
- **The API exits before it listens.** It dials Postgres and Redis first. Check `just migstat` and `tail -n 100 app.log`. `just api dev` sets `APP_ID` and `ENVIRONMENT`.
- **A health check fails.** Drop `--fail` and use `curl -i` on the same three `/api/v1/devutil/` paths.
- **A database is missing.** Init SQL runs only on a new Postgres volume. Create the database, or reset the volume. Resetting deletes local Postgres, Redis, RabbitMQ, and RustFS data.

Optional, and separate from the API: `just logs` (Dozzle on `:8888`), `just ci` (Jenkins `:8081`, Nexus `:8082`), `just bao` (OpenBao `:8200`). Traefik (`just traefic`) also binds port `8080`.
