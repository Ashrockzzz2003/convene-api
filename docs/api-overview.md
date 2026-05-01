# API Overview

This section should document your service boundaries, auth model, and core endpoints.

Current auth/account-state behavior:

- Auth uses access + refresh token flows under `/api/v1/auth`.
- User account activation state is persisted via `User.isActive`.
- Deactivated users cannot login or refresh sessions.
- Deactivating a user revokes all active sessions.

Recommended next additions:

- Authentication flows
- Paper submission endpoints
- Event lifecycle endpoints
