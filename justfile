set dotenv-filename := ".env"
set dotenv-load := true

GOOSE_DRIVER := "postgres"
GOOSE_MIGRATION_DIR := "internal/infra/db/migrations/"
GOOSE_DBSTRING := env("DATABASE__URL")

import 'recipes/utils.just'
import 'recipes/db.just'
import 'recipes/api.just'
import 'recipes/worker.just'
import 'recipes/gen.just'
