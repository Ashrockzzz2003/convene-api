# Handoff: Transport independent legs → Android

Canonical Android copy:

`android/convene/.agents/handoffs/transport-api.md`

**Breaking API:** nested `pickup` / `drop` legs; `derived_status`; allot requires `leg` + `cab_type`; DONE requires per-leg `distance_km`.

**Guest self patch:** `PATCH /api/v1/transport/self` (session, no desk perm) on the active trip:
- **Add / reschedule** a missing or `SCHEDULED` leg via `{ "leg": "drop", "schedule": { … } }`
- **Cancel** an unassigned leg via `{ "leg": "pickup", "status": "CANCELLED", "cancellation_reason": "…" }`
- `ALLOTTED` / `DONE` legs stay desk-only (`PATCH /transport/:id`)

**Campus side:** each leg has `campus_location`. Guests always get `COLLEGE` (cannot set it). Desk may set `COLLEGE` | `AB3_FRONT_DESK` | `AB2_FRONT_DESK` (pickup = campus drop-off; drop = campus pickup).

**Change request (assigned legs):** Guest cannot cancel/reschedule `ALLOTTED` directly.
- `POST /transport/self/change-request` `{ "leg", "intent": "CANCEL"|"RESCHEDULE", "message", "proposed_schedule"? }` — replaces any open request on that leg; leg stays `ALLOTTED`.
- `DELETE /transport/self/change-request?leg=pickup` — withdraw.
- Response / list DTOs expose `leg.change_request` for desk + guest.
- Desk resolve via normal `PATCH` / `allot` (clears the open request).

## Kickoff

> Read `.agents/handoffs/transport-api.md`. Rebuild Transport UI against `/api/v1/transport` two-leg model…
