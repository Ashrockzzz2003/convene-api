# Convene server

Convene's Go API and background workers live in this repository. The default local stack is PostgreSQL 16, Redis 7, and RustFS. The API listens on port `8080`.

Repository layout and how a request moves through the code: [DESIGN.md](DESIGN.md).

Production (Cloud Run + Neon): [deployment/README.md](deployment/README.md).

Demo data (reset Neon + API seed):

```bash
just reset-demo    # wipe app tables; recreate admin@gmail.com + ACL orgs
just seed-demo     # POST demo rows via API (BASE_URL); pin passwords to acmamrita
```

## Prerequisites

Install these on the host:

- [Git](https://git-scm.com/)
- [mise](https://mise.jdx.dev/)
- [Podman](https://podman.io/) or [Docker](https://www.docker.com/), with its daemon or machine running

The root `mise.toml` installs Go 1.27, Just, Atlas, and sqlc. Just uses Podman when both Podman and Docker are installed.

[Conar](https://conar.app/) and [Redis Insight](https://redis.io/insight/) are optional desktop clients. You do not need them to run the project.

## Quick start

Clone the repository and enter it:

```bash
git clone https://github.com/IAmRiteshKoushik/convene.git
cd convene
```

Install the development tools:

```bash
mise install
```

Activate mise in the current shell. This makes its tools and the environment values from `mise.toml` available:

```bash
eval "$(mise activate zsh)"
```

For Bash, replace `zsh` with `bash`. Add the matching activation command to your shell startup file if you want mise enabled in new terminals.

Start PostgreSQL, Redis, and RustFS:

```bash
just podup
```

Apply the database migrations:

```bash
just migup
```

Start the API in development mode:

```bash
just api dev
```

Keep that process running. In another terminal, check the API, PostgreSQL, and Redis:

```bash
curl --fail -H 'Content-Type: application/json' http://localhost:8080/api/v1/devutil/health
curl --fail -H 'Content-Type: application/json' http://localhost:8080/api/v1/devutil/db-health
curl --fail -H 'Content-Type: application/json' http://localhost:8080/api/v1/devutil/kv-health
```

Each successful check returns HTTP 200. Stop the API with `Ctrl-C`. Stop the local containers without deleting their data:

```bash
just poddown
```

## Local services

`just podup` starts only the services needed by the API.

| Service | Address | Default credentials |
| --- | --- | --- |
| API | `http://localhost:8080` | None |
| PostgreSQL | `localhost:5432` | User `postgres`, password `postgres` |
| Redis | `localhost:6379` | None |
| RustFS S3 API | `http://localhost:9000` | Access key `rustfsadmin`, secret `rustfsadmin` |
| RustFS console | `http://localhost:9001` | Same as the S3 API |

The PostgreSQL container creates two databases on its first start: `convene` for the application and `convene-dev` for Atlas's development database. Named volumes preserve PostgreSQL, Redis, and RustFS data across `just poddown` and `just podup`.

The checked-in defaults work without a `.env` file. If you override Compose ports or PostgreSQL credentials in `.env`, also update the matching URLs in `mise.toml` and `config/api/config.toml`. Otherwise Atlas or the API will keep using the defaults shown above.

## Common commands

Run `just help` to see the repository's full command list.

| Command | Purpose |
| --- | --- |
| `just podup` | Start PostgreSQL, Redis, and RustFS |
| `just poddown` | Stop the default containers and keep their volumes |
| `just api dev` | Build and run the API with `ENVIRONMENT=dev` |
| `just build-api` | Build `bin/api` without starting it |
| `just migstat` | Show migration status |
| `just migup` | Apply all pending migrations |
| `just migup <version>` | Apply migrations through a version |
| `just migdown` | Revert the latest migration |
| `just migdown <version>` | Revert through a version |
| `just newmig <name>` | Create an Atlas migration from `db/pgschema/` |
| `just routegen` | Regenerate the API route tree from `config/api/config.toml` |
| `just errorgen` | Regenerate custom errors from `config/errors/` |
| `sqlc generate` | Regenerate database query code |
| `go test ./...` | Run the Go test suite |

`migup`, `migdown`, and `newmig` change database state or migration files. Review the target environment and generated SQL before running them against a shared database.

## Database changes

The desired PostgreSQL schema is in `db/pgschema/`. Migrations are in `db/migrations/`, and generated query code is in `internal/infra/db/gen/`.

Use this order for a schema change:

```bash
# Edit db/pgschema/*.sql first.
just newmig describe_the_change

# Read the generated SQL in db/migrations before applying it.
just migup

# Regenerate query code when query files or result shapes changed.
sqlc generate

go test ./...
```

Do not edit files under `internal/infra/db/gen/` by hand.

## Other generated code

The route and custom-error generators write checked-in Go files. Run the matching generator after changing its source configuration:

```bash
just routegen
just errorgen
go test ./...
```

Generated files contain a `DO NOT EDIT` header.

## Optional infrastructure

These stacks are not part of the API quick start:

| Command | Services |
| --- | --- |
| `just logs` | Local log tail and Dozzle on `http://localhost:8888` |
| `just ci` | Jenkins on port `8081` and Nexus on port `8082` |
| `just traefic` | Traefik on ports `80`, `443`, and `8080` |
| `just bao` | OpenBao development server on port `8200` |

The CI and Traefik Compose files use an external network named `proxy`. Their socket mounts are configured for the project's Podman setup. Read the files in `deployment/` before using these stacks with Docker. Traefik's dashboard uses port `8080`, so it cannot run beside the API without a port change.

The `apihot`, worker, and `allpodsup` recipes are not part of the supported setup path. Their current configuration refers to missing paths or files. Use `just api dev` for the API, use `go run ./cmd/email-worker` for the email-worker stub, and start optional Compose stacks with the individual commands above.

## Troubleshooting

### A command installed by mise is missing

Confirm that the repository tools resolve in the current shell:

```bash
mise ls --current
eval "$(mise activate zsh)"
```

Use `bash` instead of `zsh` when appropriate. Run commands from the repository root because the API and generators use repository-relative config paths.

### Containers do not start

Check that Podman or Docker is running, then inspect the default stack:

```bash
just --evaluate compose_runtime
podman ps
# Or, when Docker is the selected runtime:
docker ps
```

Ports `5432`, `6379`, `9000`, and `9001` must be free. The API also needs port `8080`.

### The API exits during startup

The API connects to PostgreSQL and Redis before opening port `8080`. Check the containers, migration state, and application log:

```bash
just migstat
tail -n 100 app.log
```

The API command must set both `APP_ID` and `ENVIRONMENT`. `just api dev` does this for local development.

### A database is missing after startup

The initialization script runs only when PostgreSQL creates a fresh data volume. If an older volume predates the `convene` or `convene-dev` database, create the missing database manually or reset the local PostgreSQL volume. Resetting Compose volumes deletes all local PostgreSQL, Redis, and RustFS data.

### A health check fails

Run the check without `--fail` to see the response body:

```bash
curl -i -H 'Content-Type: application/json' http://localhost:8080/api/v1/devutil/health
```

Use `/api/v1/devutil/db-health` to check PostgreSQL and `/api/v1/devutil/kv-health` to check Redis. These routes require the `Content-Type: application/json` header, including for `GET` requests.
