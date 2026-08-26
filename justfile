set dotenv-filename := ".env"
set dotenv-load := true

GOOSE_DRIVER := "postgres"
GOOSE_MIGRATION_DIR := "internal/infra/db/migrations/"
GOOSE_DBSTRING := env("DATABASE_URL")

import 'recipes/compose.just'
import 'recipes/db.just'
import 'recipes/api.just'
import 'recipes/worker.just'
import 'recipes/gen.just'

# See the list of commands available
[group("utils")]
help:
  @just --list

# Alternative alias for help command
[group("utils")]
list: help

