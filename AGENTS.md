# Repository Guidelines

## Project Structure & Module Organization

Core application code lives in `src/`.

- `src/api/*`: route modules (`handler.ts`, `index.ts`, optional `models.ts`/`model.ts`)
- `src/service/*`: business logic services
- `src/datarepo/*`: data-access repositories
- `src/app/*`: bootstrap/server wiring (API, workers, Redis, Prisma, queue)
- `src/workers/*`: background workers (email, cleanup)
- `src/config/*`, `src/middleware/*`, `src/utils/*`: shared infrastructure
- `src/templates/*`: email HTML templates

Other key directories: `prisma/` (schema/migrations), `docs/` (VitePress docs), `bruno/` (API collection), `dist/` (build output).

## Build, Test, and Development Commands

- `bun install`: install dependencies.
- `bun run dev:api`: run API server with watch mode.
- `bun run dev:wemail` / `bun run dev:wcleanup`: run workers in watch mode.
- `bun run build`: compile API and workers via TypeScript configs.
- `bun run lint` / `bun run lint:fix`: run or auto-fix lint issues with Oxlint.
- `bun run fmt` / `bun run fmt:check`: format or check formatting with Oxfmt.
- `bun run db:migrate`, `bun run db:gen`, `bun run db:deploy`: Prisma migration/client workflows.
- `bun run docs:dev`: run local docs site.

## Coding Style & Naming Conventions

Use TypeScript with strict settings (`tsconfig.json`). Follow Oxfmt defaults; run `bun run fmt` before PRs. Use Oxlint for static checks.

- Indentation: rely on formatter output (do not hand-format).
- Filenames: kebab-case for modules (for example `status-updates`), with route files named `handler.ts` and `index.ts`.
- Keep aliases via `@/*` for imports rooted at `src/`.

## Testing Guidelines

There is no automated test suite checked in yet. For any non-trivial change:

- add focused tests (prefer `*.test.ts` near changed modules or a `tests/` folder),
- include manual verification steps in PR notes (endpoint, payload, expected response),
- run `bun run lint` and `bun run build` as minimum quality gates.

## Commit & Pull Request Guidelines

Recent commits use short, imperative messages (for example `update user routes`, `add auth/login implementation post-refactor`). Follow that style, keep scope small, and group related edits.

PRs should include:

- a concise summary of behavior changes,
- linked issue/task (if available),
- API examples or screenshots when responses/docs/UI change,
- migration/config notes when touching `prisma/`, `compose.yml`, or `.env.example`.
