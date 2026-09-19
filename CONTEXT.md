# Authentication and authorization glossary

- **API prefix**: The configurable base path for every public API route. It is read at startup, falls back to `/api/v1`, and is not hot-reloaded.
- **Effective capability**: A current, server-derived permission code that a frontend may use for conditional navigation. It is not an authorization grant.
- **Organization context**: The organization named by an organization-scoped request. A client-selected context never grants authority.
- **Organization head**: A protected appointment held through a membership. An organization has at most one current head, while a user may hold head appointments in any number of organizations through their separate memberships.
- **Session**: A revocable server-side authorization record for one user and client installation or browser profile.
- **ETag precondition**: A version value for selected lifecycle resources that a mutation must present to prevent a stale client from overwriting a concurrent change.
- **Idempotency key**: A client-provided key that lets the server replay the original result of a retried state-changing request without repeating its effect.
