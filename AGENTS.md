# Repository guide

This guide applies across the repository. Folder layout and layering: `DESIGN.md`.
Project skills: `.cursor/skills/add-api`, `.cursor/skills/test-local`, `.cursor/skills/change-schema`.
Before editing under `docs/`, read `docs/AGENTS.md`. More specific `AGENTS.md` files override this one.

## Do's and Don'ts

- The `./.agents/` directory is yours. If you would like to dump docs, context notes etc, then 
they should all belong there and not in the `docs/` directory. The `docs/` is for humans not 
agents, you can READ it's contents if you need context but you cannot WRITE to it!
- Do not make commits by yourself unless explicitly told to do so.
- Use `./.agents/handoffs/` during the `$handoff` skill and pick up from there when resuming work.

## API Flow

```sh
just podup
just migup
just api dev
```

## Code and generated files

Application entry points live in `cmd/`. Most application code lives in `internal/`. Configuration lives in `config/`. Generators live in `devtools/codegen/`. Compose files live in `deployment/`.

Do not edit generated files by hand. This includes:

- `internal/api/routeTree.gen.go`
- `internal/custerr/*.gen.go`
- `internal/infra/db/gen/*.go`

Regenerate them with the owning command:

```sh
just routegen
just errorgen
sqlc generate
```

## Database work

Edit `db/pgschema/` first and get confirmation from the user before generating migrations.

Generate migrations with:

```sh
just newmig describe_the_change
```

Read generated SQL in `db/migrations/` and get user confirmation before applying 
it against the database. `just migup` and `just migdown` change database state. 
Do not run them just to check recipe syntax. Use `just migstat` or 
`just --dry-run <recipe>` for inspection.

Run `sqlc generate` after changing queries or query result shapes.

Reuse existing sqlc queries and datarepo methods. Do not add a near-duplicate `SELECT` for a new endpoint. Name queries after the table access, not the HTTP handler. Widen an existing query if it is almost right; map subsets in Go.

Format handwritten SQL queries consistently:

- List `SELECT` expressions one per line. Do not use `*` in application queries.
- Put `JOIN` conditions on an indented `ON` line.
- Put each `SET` assignment on its own line.
