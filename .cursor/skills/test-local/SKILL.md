---
name: test-local
description: >-
  Boot the local Convene stack and exercise HTTP endpoints with curl or the
  Bruno API collection. Use when the user wants to run the API locally, test
  routes, verify health checks, or check login after a code change.
---

# Test local changes

Work from the repository root. Prefer `just api dev` over `just apihot` (Air still points at `cmd/server`).

## Boot

```sh
just podup
just migup
just api dev
```

`just podup` starts Postgres, Redis, RabbitMQ, and RustFS from `deployment/compose.yml`.

### Port 5432 already in use

System Postgres often binds `5432`. Map the Compose database to `5433` and override the API URL (honored in `cmd/api`):

```sh
POSTGRES_PORT=5433 docker compose -f deployment/compose.yml up -d
export DATABASE_URL='postgres://postgres:postgres@localhost:5433/convene?sslmode=disable'
export ATLAS_DEV_DATABASE_URL='postgres://postgres:postgres@localhost:5433/convene-dev?sslmode=disable'
just migup
DATABASE_URL="$DATABASE_URL" just api dev
```

### Wrong `atlas` binary

`just migup` calls `atlas`. If `atlas --help` talks about MongoDB, that is the wrong CLI. Use Ariga Atlas (`atlas migrate apply --env api`).

## HTTP rules

- Base URL: `http://localhost:8080/api/v1`
- Send `Content-Type: application/json` on **every** request, including GET
- Service health: `GET /{service}/health` (always registered)
- Dependency probes (devutil): `/devutil/db-health`, `/kv-health`, `/amqp-health`, `/rustfs-health`

```sh
HDR=(-H 'Content-Type: application/json')
BASE=http://localhost:8080/api/v1
curl -sS "${HDR[@]}" "$BASE/devutil/health"
curl -sS "${HDR[@]}" "$BASE/devutil/db-health"
```

Bruno collection: [IAmRiteshKoushik/convene-api-collection](https://github.com/IAmRiteshKoushik/convene-api-collection), environment `local`.

## After code changes

1. Rebuild (`just build-api` or `just api dev`).
2. Hit the changed route and one adjacent health/login path so shared middleware still works.
3. If SQL or sqlc output changed, confirm the live schema matches (`just migstat`) before blaming the handler.
4. Login requires a **verified** user (`email_verified` and `state = active`). Seed or SQL-update verification; `POST /auth/register` returns `202` and does not log the user in.

Default collection login body uses `admin@gmail.com`. Password must be 8–32 characters (`admin` is rejected; `admin123` is valid).

## Do not

- Run `just migup` / `just migdown` just to check recipe syntax (`just migstat` or `just --dry-run`)
- Write into `docs/` (human docs). Notes go in `.agents/`
- Commit `.env`, `bin/`, or `*.log`
