set dotenv-filename := ".env"
set dotenv-load := true

GOOSE_DRIVER := "postgres"
GOOSE_MIGRATION_DIR := "internal/db/migrations/"
GOOSE_DBSTRING := env("DATABASE__URL")

help:
  @just --list

# --- Database Related Commands
# For creating new migrations
newmig name:
    @goose -dir "{{GOOSE_MIGRATION_DIR}}"  "{{GOOSE_DRIVER}}" "{{GOOSE_DBSTRING}}" create {{name}} sql
# Incrementally applying migrations by either a certain count or all at once
up version="":
    @if [ -z "{{version}}" ]; then \
        goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" up; \
    else \
        goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" up-to {{version}}; \
    fi
# Removing migrations
down version="":
    @if [ -z "{{version}}" ]; then \
        goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" down; \
    else \
        goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" down-to {{version}}; \
    fi
# Checking migration status
migstat:
    @goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" status

# --- API Related Commands
# For building API
build-api:
  @go build -o bin/server ./cmd/server
# For running API server (with hot-reload)
apihot:
  @air -c .air.server.toml
# For running API server in production
api: build-api
  @APP_ID="convene-api" ./bin/server

# --- Worker Related Commands
# For building Worker
build-worker:
  @go build -o bin/worker ./cmd/worker
# For running worker (with hot-reload)
workerhot:
  @air -c .air.worker.toml
# For running worker in production
worker: build-worker
  @./bin/worker
