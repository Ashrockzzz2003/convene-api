# Authentication and authorization glossary

- **API prefix**: The configurable base path for every public API route. It is read at startup, falls back to `/api/v1`, and is not hot-reloaded.
- **Effective capability**: A current, server-derived permission code that a frontend may use for conditional navigation. It is not an authorization grant.
- **Organization context**: The organization named by an organization-scoped request. A client-selected context never grants authority.
- **Organization head**: A protected appointment held through a membership. An organization has at most one current head, while a user may hold head appointments in any number of organizations through their separate memberships.
- **Session**: A revocable server-side authorization record for one user and client installation or browser profile.
- **ETag precondition**: A version value for selected lifecycle resources that a mutation must present to prevent a stale client from overwriting a concurrent change.
- **Idempotency key**: A client-provided key that lets the server replay the original result of a retried state-changing request without repeating its effect.
- **Participant label**: A temporary, single text classification on a user, initially used to distinguish students from guests. It grants no authority and may be replaced or removed later.
- **Transportation request**: A user-originated, globally scoped intent to receive transportation between readable pickup and drop-off addresses. It is distinct from hospitality-created transportation and requires hospitality-member review followed by final approval from the hospitality head, unless that head approves directly. Its lifecycle state is stored as text and controlled by application-layer transition rules.
- **Transportation**: The participant's approved transportation, established by final request approval or directly by hospitality. Hospitality members later add or edit its operational details; pickup and drop-off changes use the change-request approval flow.
- **Transportation history**: An append-only application-maintained record of transportation and request state transitions, approvals, rejections, withdrawals, change requests, and staff edits, including actor and timestamp.
- **Transportation passenger**: Either an authenticated user who can request, view, and change their transportation, or a minimal guest contact created by hospitality. Staff submit change requests for a contact guest.
