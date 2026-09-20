---
name: change-schema
description: >-
  Change the Convene PostgreSQL schema with Atlas and regenerate sqlc query
  code. Use when the user asks for a migration, new table, column, pgschema
  edit, sqlc generate, or database schema change.
---

# Change the database schema

## Order

1. Edit the **desired** schema in `db/pgschema/`. Do not start in `db/migrations/`.
2. Stop and show the user the pgschema diff. Wait for confirmation.
3. `just newmig short_snake_name` (Ariga Atlas, env `api` in `atlas.hcl`).
4. Read the new file under `db/migrations/`. Confirm with the user before applying.
5. `just migup` — changes live database state. Needs `DATABASE_URL` and `ATLAS_DEV_DATABASE_URL`.
6. If `internal/infra/db/queries/` changed or result shapes changed, `sqlc generate`.
7. Fix call sites under `internal/datarepo/` if generated signatures changed.
8. `go build ./cmd/api` and follow [test-local](../test-local/SKILL.md).

Never edit `internal/infra/db/gen/` by hand.

## Reuse queries

sqlc output is a shared library. Before adding SQL:

1. Grep `internal/infra/db/queries/` for the same table, `WHERE`, and `JOIN`.
2. Reuse the existing query from any datarepo. Two methods may share one sqlc function.
3. If the existing query is missing a column the new caller needs, add that column to it. Do not copy the query and drop/add a few fields.
4. Name `-- name:` after the access pattern (`GetUserIdentityByEmailForUpdate`), not the HTTP use case.
5. Keep queries in the table/domain `.sql` file. Do not add `login.sql` / `resend.sql` next to a handler.

## Query style (handwritten SQL)

- One `SELECT` expression per line. No `*` in application queries.
- Put `JOIN` conditions on an indented `ON` line.
- Put each `SET` assignment on its own line.

## Checksums

If `atlas migrate apply` reports a checksum mismatch, inspect the named SQL file. Only run `atlas migrate hash` after confirming the migration content is intentional.

## Atlas CLI

`just newmig` / `just migup` invoke `atlas`. It must be [Ariga Atlas](https://atlasgo.io), not MongoDB Atlas CLI.
