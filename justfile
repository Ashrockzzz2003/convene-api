set dotenv-filename := ".env"
set dotenv-load := true

GOOSE_DRIVER := "postgres"
GOOSE_MIGRATION_DIR := "internal/infra/db/migrations/"
GOOSE_DBSTRING := env("DATABASE__URL")

# See the list of commands available
[group("utils")]
help:
  @just --list

# Alternative alias for help command
[group("utils")]
list: help

[group("utils")]
pods:
  @podman compose up -d
  @podman compose -f logs.compose.yml up -d

# --- Database Related Commands
# For creating new migrations
[group("db")]
newmig name:
    @goose -dir "{{GOOSE_MIGRATION_DIR}}"  "{{GOOSE_DRIVER}}" "{{GOOSE_DBSTRING}}" create {{name}} sql
# Incrementally applying migrations by either a certain count or all at once
[group("db")]
up version="":
    @if [ -z "{{version}}" ]; then \
        goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" up; \
    else \
        goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" up-to {{version}}; \
    fi
# Removing migrations
[group("db")]
down version="":
    @if [ -z "{{version}}" ]; then \
        goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" down; \
    else \
        goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" down-to {{version}}; \
    fi
# Checking migration status
[group("db")]
migstat:
    @goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" status

# --- API Related Commands
# For building API
[group("api")]
build-api:
  @go build -o bin/server ./cmd/server
# For running API server (with hot-reload)
[group("api")]
apihot:
  @air -c .air.server.toml
# For running API server in production
[group("api")]
api: build-api
  @APP_ID="convene-api" ./bin/server

# --- Worker Related Commands
# For building Worker
[group("worker")]
build-worker:
  @go build -o bin/worker ./cmd/worker
# For running worker (with hot-reload)
[group("worker")]
workerhot:
  @air -c .air.worker.toml
# For running worker in production
[group("worker")]
worker: build-worker
  @./bin/worker
