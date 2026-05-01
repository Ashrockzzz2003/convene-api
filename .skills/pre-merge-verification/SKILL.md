# Skill: pre-merge-verification

## Purpose

Run a consistent pre-merge sanity gate for backend changes.

## Trigger When

- User asks "ready to merge?" or asks for final verification.
- Significant API/schema/auth code was changed.

## Enforced Workflow

1. Run compile:
   - `bun run build:api`
2. If worker code changed, also run:
   - `bun run build:workers`
3. If Prisma schema changed:
   - Ensure `bun run db:gen` was run after schema edits.
   - Call out migration requirement.
4. Optional quality checks if requested:
   - `bun run lint:ci`
   - `bun run fmt:check`
5. Summarize risks:
   - Untested paths
   - Remaining `501` endpoints in touched domain
   - Any assumptions

## Output Requirements

- Pass/fail for each executed check.
- Explicit unresolved risks list.
- Clear merge recommendation: `ready` / `not ready`.

## Guardrails

- Do not mark `ready` if required checks failed.
- Do not hide unrun checks; mark them as not run.
