# Skill: docs-sync-after-api-change

## Purpose

Keep API docs accurate immediately after route/behavior changes.

## Trigger When

- Endpoints are added/removed/renamed.
- Endpoint semantics or auth behavior changes.
- Status of endpoint changes from `501` to implemented.

## Enforced Workflow

1. Update `docs/routes.md`:
   - Add/remove endpoints.
   - Update endpoint descriptions to actual behavior.
2. Update `docs/api-overview.md` if auth/session/account-state semantics changed.
3. Verify stale references are removed (e.g. deleted endpoints).
4. Run a search to confirm docs reflect new terms and no old ones remain.

## Output Requirements

- List doc files changed.
- List key behavior statements added/removed.
- Confirm stale endpoint references were checked.

## Guardrails

- Do not document features that are not implemented.
- Do not leave removed endpoints in docs.
