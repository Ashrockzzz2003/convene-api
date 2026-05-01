# Skill: api-endpoint-implementation

## Purpose

Implement API endpoints using existing project patterns without inventing new architecture.

## Trigger When

- User asks to implement endpoints under `src/api/**`.
- A route exists but handler returns `status-not-implemented`.

## Enforced Workflow

1. Inspect existing route + handler + service + repo in the same domain.
2. Mirror established layering:
   - `src/api/<domain>/models.ts` (validators/types)
   - `src/api/<domain>/handler.ts` (thin request/response mapping)
   - `src/service/<domain>/service.ts` (business logic)
   - `src/datarepo/<domain>/repo.ts` (DB access + AppError mapping)
3. Reuse `sendHttpError` in handlers.
4. Keep handler signatures typed with `Context` (never `any`).
5. Keep existing route paths and route entries intact unless explicitly asked.
6. Run `bun run build:api`.
7. Report what remains `501` after implementation.

## Output Requirements

- List implemented endpoints.
- List changed files.
- State build result.

## Guardrails

- Do not introduce new framework/style conventions.
- Do not remove unrelated routes.
- Do not bypass service/repo layers by writing DB logic in handlers.
