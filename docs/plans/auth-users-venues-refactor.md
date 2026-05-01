# Auth, Users, and Venues Refactor Plan

## Objective

Refactor the `auth`, `users`, and `venues` modules across `src/api`, `src/service`, and `src/datarepo` to reduce contract drift, improve correctness, and make the codebase easier to extend without repeating the same patterns.

## Scope

- `src/api/auth/*`
- `src/api/users/*`
- `src/api/venues/*`
- `src/service/auth/service.ts`
- `src/service/users/service.ts`
- `src/service/venues/service.ts`
- `src/datarepo/auth/repo.ts`
- `src/datarepo/users/repo.ts`
- `src/datarepo/venues/repo.ts`

## Priority 0: Correctness and Contract Fixes

These are behavior-level issues where the current API surface does not match the implementation or can leave invalid state behind.

### 1. Remove or fully implement `avatarUrl` in `auth/me`

Problem:

- `PATCH /auth/me` accepts `avatarUrl`.
- The value is ignored by the service and repo.
- There is no corresponding field in the current schema.

Status:

- Completed on 2026-05-01 by removing `avatarUrl` from the auth request validator.

Follow-up:

- If profile avatars become in scope later, add a persisted field first, then wire it through repo/service/response and document the contract.

Files:

- `src/api/auth/models.ts`
- `src/service/auth/service.ts`
- `src/datarepo/auth/repo.ts`

### 2. Align the user roles API with the actual data model

Problem:

- The API exposes `roles: string[]`.
- The system actually stores a single `User.type`.
- `assignUserRoles` uses only the first role.
- `removeUserRole` rewrites the role to `"other"` instead of removing a relation.

Actions:

- Choose one model and enforce it consistently.
- If the system is single-role, rename the endpoints and contracts accordingly.
- If the system needs multi-role support, add a proper relational model and implement true add/remove behavior.
- Remove fallback semantics like `"other"` unless they are explicitly part of the domain model.

Files:

- `src/api/users/models.ts`
- `src/api/users/index.ts`
- `src/service/users/service.ts`
- `prisma/schema.prisma`

### 3. Make multi-step writes transactional

Problem:

- Several flows perform multiple dependent writes without a transaction.
- Failure in the middle can leave partial state.

High-risk examples:

- Create user, then create credentials account.
- Reset password, then revoke sessions.
- Change password, then revoke sessions.
- Deactivate user, then revoke sessions.
- Refresh token rotation, where the old session is deleted before the new one is created.

Actions:

- Move these flows to transaction boundaries in the service or repo layer.
- For refresh token rotation, ensure the replace-session flow is atomic.
- Add tests for rollback behavior.

Files:

- `src/service/auth/service.ts`
- `src/service/users/service.ts`
- `src/datarepo/auth/repo.ts`
- `src/datarepo/users/repo.ts`

### 4. Normalize missing-record and unique-constraint handling

Problem:

- Some operations pre-check existence and return `NOT_FOUND`.
- Others rely on Prisma update/delete failures and convert them to `DB_ERROR`.
- Unique constraints such as `User.email`, `User.orgId`, and `Venue.name` are likely returning `500` instead of `409`.

Actions:

- Add consistent error translation for known Prisma error codes.
- Convert unique violations to `CONFLICT`.
- Convert missing-record update/delete failures to `NOT_FOUND`.
- Apply the same behavior across auth, users, and venues.

Files:

- `src/datarepo/auth/repo.ts`
- `src/datarepo/users/repo.ts`
- `src/datarepo/venues/repo.ts`
- `src/utils/errors.ts`
- `src/utils/http.ts`

## Priority 1: Boundary Cleanup and Shared Patterns

These are structural issues that increase maintenance cost and drift.

### 5. Move authentication extraction into shared middleware

Problem:

- Authenticated handlers manually read cookies and verify access tokens.
- The logic is duplicated and tied to cookie-based access.

Actions:

- Add middleware that resolves the authenticated user from the access token.
- Expose typed auth context to handlers.
- Centralize failure behavior for missing/invalid tokens.
- Use shared cookie-name constants everywhere.

Files:

- `src/api/auth/handler.ts`
- `src/utils/auth-cookies.ts`
- `src/utils/token/*`
- `src/middleware/*`

### 6. Standardize request validation at the API boundary

Problem:

- `limit` and `offset` are accepted as raw strings and parsed in services.
- Common validators like `idSchema` and email normalization are duplicated.
- Venue `meta` validation is narrower than the persistence model.

Actions:

- Add shared validators for ids, emails, pagination, and password fields.
- Coerce query values into typed numbers before they reach the service layer.
- Decide whether `meta` is object-only or any valid JSON, then enforce that choice consistently.

Files:

- `src/api/auth/models.ts`
- `src/api/users/models.ts`
- `src/api/venues/models.ts`
- `src/service/users/service.ts`
- `src/service/venues/service.ts`

### 7. Replace duplicated literals and ad hoc domain constants

Problem:

- `"credentials"` appears in multiple layers.
- Cookie names are partly centralized, partly hardcoded.
- Role fallback values such as `"other"` are embedded in business logic.

Actions:

- Move provider ids, role defaults, and auth-cookie identifiers into shared domain constants.
- Prevent route/service/repo drift by importing the same constants from one place.

Files:

- `src/service/auth/service.ts`
- `src/service/users/service.ts`
- `src/datarepo/users/repo.ts`
- `src/api/auth/handler.ts`

### 8. Reduce handler casting and improve typed contexts

Problem:

- Many handlers rely on `c as SomeContext`.
- The route boundary already knows body/query/params types, but the handlers are not structured to preserve that safely.

Actions:

- Introduce typed handler helpers or Elysia patterns that preserve route-bound types.
- Reduce repeated casts for `params`, `query`, and `body`.
- Use shared response helpers where the handler pattern is identical.

Files:

- `src/api/auth/handler.ts`
- `src/api/users/handler.ts`
- `src/api/venues/handler.ts`

## Priority 2: Service and Repository Design Cleanup

These changes improve maintainability and prepare the modules for growth.

### 9. Consolidate duplicated DTO and projection shapes

Problem:

- API, service, and repo layers repeat similar response shapes.
- Some types are already drifting from actual returned values.

Actions:

- Define shared read models or mapper functions per aggregate.
- Reuse Prisma select objects where practical.
- Make service return types derive from shared model definitions instead of inline object literals.

Files:

- `src/service/auth/service.ts`
- `src/service/users/service.ts`
- `src/service/venues/service.ts`
- `src/datarepo/auth/repo.ts`
- `src/datarepo/users/repo.ts`
- `src/datarepo/venues/repo.ts`

### 10. Remove stale and misleading repository/service surface area

Problem:

- `findUserForLoginByEmail` is only an alias for `findUserByEmail`.
- Some handler factories expose `notImplemented` even when routes do not use it.
- Venue routes expose unfinished endpoints directly.

Actions:

- Delete no-op aliases unless there is a planned specialization.
- Remove dead exports from handler factories.
- Hide unfinished routes until there is a real contract behind them, or move them under an explicit backlog section.

Files:

- `src/datarepo/auth/repo.ts`
- `src/api/auth/handler.ts`
- `src/api/users/handler.ts`
- `src/api/venues/handler.ts`
- `src/api/venues/index.ts`

### 11. Tighten account creation rules

Problem:

- The model does not enforce one account per provider per user.
- The API allows invalid combinations such as a `credentials` account without a password.

Actions:

- Add domain rules for supported providers and required fields.
- Consider a uniqueness constraint on `(userId, providerId)`.
- Enforce provider-specific validation before writes.

Files:

- `src/api/users/models.ts`
- `src/service/users/service.ts`
- `src/datarepo/users/repo.ts`
- `prisma/schema.prisma`

## Priority 3: API Consistency and Documentation Cleanup

These are lower-risk but worth addressing once the correctness and structure are in place.

### 12. Standardize success responses and status codes

Problem:

- Delete/revoke actions return `200` with ad hoc messages.
- Similar operations do not follow a shared convention.

Actions:

- Pick conventions for mutation responses:
  - `201` for creates
  - `200` for updates with a response body
  - `204` for deletes/revocations without a response body
- Apply them consistently across auth, users, and venues.

Files:

- `src/api/auth/handler.ts`
- `src/api/users/handler.ts`
- `src/api/venues/handler.ts`

### 13. Document trusted proxy assumptions around auth metadata

Problem:

- `x-forwarded-for` is used directly for session metadata.
- This is only safe behind trusted proxy infrastructure.

Actions:

- Document the deployment assumption.
- Centralize IP extraction behind infra-aware request utilities.
- Ignore or sanitize forwarded headers when the request path is not trusted.

Files:

- `src/api/auth/handler.ts`
- `src/utils/*`
- deployment docs

## Suggested Execution Order

### Phase 1

- Align role API with the real role model.
- Add transactional boundaries for multi-step writes.
- Normalize Prisma error translation.

### Phase 2

- Introduce auth middleware and typed authenticated context.
- Standardize validators and pagination coercion.
- Centralize shared constants.

### Phase 3

- Consolidate DTOs and read models.
- Clean stale repo/handler surface.
- Tighten account creation rules and persistence constraints.

### Phase 4

- Standardize status codes and response shapes.
- Remove or implement unfinished venue endpoints.
- Document proxy and session metadata assumptions.

## Validation Expectations

Each refactor batch should include:

- focused tests for changed service logic
- endpoint-level verification for request/response contracts
- `bun run lint`
- `bun run build`

Recommended additions:

- transaction rollback tests for create/reset/deactivate flows
- auth middleware tests for missing/invalid/expired tokens
- constraint-mapping tests for duplicate email, duplicate venue name, and duplicate org id
