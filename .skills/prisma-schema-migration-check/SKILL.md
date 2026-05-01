# Skill: prisma-schema-migration-check

## Purpose

Keep Prisma schema, generated client, and runtime DB state aligned.

## Trigger When

- Any change to `prisma/schema.prisma`.
- Type errors suggest Prisma client drift.
- New field/model is used in TypeScript but missing in generated types.

## Enforced Workflow

1. Confirm schema change in `prisma/schema.prisma`.
2. Regenerate client:
   - `bun run db:gen`
3. Run compile check:
   - `bun run build:api`
4. If DB migration is required, explicitly call it out:
   - local: `bun run db:migrate`
   - deploy: `bun run db:deploy`
5. Verify code paths using new fields compile after generation.

## Output Requirements

- State whether client drift existed.
- Confirm `db:gen` run status.
- Confirm build status.
- State migration action required/not required.

## Guardrails

- Do not claim migration applied unless command was run.
- Do not patch around missing generated types with unsafe workarounds when schema is source-of-truth.
