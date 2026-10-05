# Accommodation Partner API

Convene is the accommodation inventory of record. The ACM Compute registration
backend calls these endpoints to check bed availability, hold a room while the
guest pays, and confirm the hold after payment.

**Cloud Run *dev*** (existing service `convene-api`, URL unchanged)

`https://convene-api-u4i6xemyda-uc.a.run.app/api/v1/accommodation/partner`

**Cloud Run *prod*** (new service `convene-api-prod`, empty DB)

`https://convene-api-prod-u4i6xemyda-uc.a.run.app/api/v1/accommodation/partner`

Keys differ per environment (`.env.dev` / `.env.prod`). Do not mix them.

**Local**

`http://localhost:8080/api/v1/accommodation/partner`

The API key is delivered out of band. Do not put it in a browser, a mobile app,
or a public repo.

```
availability (with stay dates)  →  allocate (PENDING hold, 24h)  →  guest pays  →  verify (CONFIRMED)
```

Stay nights are slots. Checkout on the morning of day N frees the bed for
someone checking in on day N. Occupancy is half-open `[check_in, check_out)`:

`new_in < existing_out AND new_out > existing_in`

A 1–3 Dec stay occupies the nights of the 1st and 2nd, not the 3rd.

**One live booking per email**, strictly — `PENDING` or `CONFIRMED`. A second
allocate for the same Gmail is `409` even if the nights do not overlap (1–3
then 4–7 is not allowed). Expired holds do not count.

Conference window (UTC): **1 Dec 2026 00:00** through **8 Dec 2026 00:00**
(checkout morning of the 8th if they stay the night of the 7th). Stays outside
that window are `400`.

If the hold expires before verify, those nights are released and the guest must
allocate again.

---

## Auth

Send these on every request:

| Header | Required | Value |
| --- | --- | --- |
| `X-Api-Key` | always | shared secret |
| `Content-Type` | every `POST` | `application/json` |
| `Accept` | recommended | `application/json` |

- Missing or wrong key → `401` `ERR_CODE_API_KEY_INVALID`
- Server has no keys configured → `503`
- No cookies, no session, no CSRF. Server-to-server only.

---

## Envelope

Success:

```json
{ "data": { }, "error": null }
```

Failure:

```json
{
  "data": null,
  "error": {
    "type": "ERR_KIND_CONFLICT",
    "code": "ERR_CODE_RESOURCE_CONFLICT",
    "description": {
      "message": "guest already has an active allotment",
      "data": { "allocation_id": "01a1…", "status": "PENDING" }
    }
  }
}
```

Branch on HTTP status + `error.code`. On `409`, read `error.description.data`.

---

## Room category

Four attributes. `sharing` is derived from room capacity (`capacity > 1`);
it is not stored on the room.

| Field | Values | Frontend mapping |
| --- | --- | --- |
| `gender` | `MALE` \| `FEMALE` | BOYS → `MALE`, GIRLS → `FEMALE` |
| `sharing` | `true` \| `false` | `"2 AC"` → sharing + AC; `"1 AC"` → non-sharing + AC |
| `ac` | `true` \| `false` | AC / Non-AC |
| `attached_bathroom` | `true` \| `false` | attached bathroom yes / no |

---

## 1. Availability

```
GET /availability?check_in=2026-12-01T00:00:00Z&check_out=2026-12-03T00:00:00Z&gender=FEMALE&sharing=true&ac=true&attached_bathroom=true
```

`check_in` and `check_out` are **required** RFC 3339 timestamps. Occupancy is
counted only for allotments that overlap that window. Do not omit dates and do
not default to the whole conference — that would hide inventory for short stays.

Category query params are optional.

- Omit any of them to get one row per matching combination (full matrix when all omitted).
- Booleans accept `true` / `false` / `1` / `0` (case-insensitive).
- `gender` is case-insensitive (`female` → `FEMALE`).
- A fully specified combo with no rooms still returns **one** row with
  `available: false` and zeros — never an empty list.
- `occupied_beds` includes `CONFIRMED` beds and unexpired `PENDING` holds that
  overlap the requested window.
- Missing dates, invalid RFC 3339, or a stay outside the conference window → `400`.

`200`

```json
{
  "data": {
    "categories": [
      {
        "category": {
          "gender": "FEMALE",
          "sharing": true,
          "ac": true,
          "attached_bathroom": true
        },
        "rooms_matching": 12,
        "total_beds": 24,
        "occupied_beds": 17,
        "available_beds": 7,
        "available": true
      }
    ]
  }
}
```

```bash
curl -sS \
  -H "X-Api-Key: $CONVENNE_PARTNER_KEY" \
  "$BASE/availability?check_in=2026-12-01T00:00:00Z&check_out=2026-12-03T00:00:00Z&gender=FEMALE&sharing=true&ac=true&attached_bathroom=true"
```

---

## 2. Allocate — place a PENDING hold

```
POST /allocations
```

`201` on success.

```json
{
  "guest_name": "Jane Doe",
  "guest_email": "jane@example.com",
  "guest_phone": "+91 98765 43210",
  "gender": "FEMALE",
  "preferences": {
    "sharing": true,
    "ac": true,
    "attached_bathroom": true
  },
  "registration_transaction_ids": ["reg_txn_123", "reg_txn_124"],
  "partner_ref": "acm-reg-7781",
  "check_in_at": "2026-12-01T00:00:00Z",
  "check_out_at": "2026-12-03T00:00:00Z",
  "notes": "optional"
}
```

| Field | Required | Notes |
| --- | --- | --- |
| `guest_name` | yes | |
| `guest_email` | yes | valid email; used as the guest key across stays |
| `gender` | yes | `MALE` or `FEMALE` |
| `preferences.sharing` | yes | bool |
| `preferences.ac` | yes | bool |
| `preferences.attached_bathroom` | yes | bool |
| `registration_transaction_ids` | yes | at least one non-blank string |
| `check_in_at` / `check_out_at` | yes | RFC 3339; must fall inside 1–8 Dec 2026 UTC; check-out after check-in |
| `guest_phone` | no | |
| `partner_ref` | no | your own reference, stored as-is |
| `notes` | no | |

What happens, atomically:

1. Stale `PENDING` holds are marked `EXPIRED`.
2. If this email already has a live (`PENDING` unexpired or `CONFIRMED`) stay:
   - same category + stay window + registration txn ids, and still `PENDING` →
     `201` with the existing hold (safe retry);
   - anything else → `409` with that `allocation_id` + `status`.
     A second stay for the same Gmail is **not** allowed, even on later nights.
3. The fullest matching room with a free bed **in this window** is locked; a
   `PENDING` hold is inserted with `expires_at = now + 24h`. The hold blocks
   those nights even if the guest never pays.
4. A Convene user is created if the email is new. `provisional_password` is
   returned **only in this response, and only when the account was just
   created**. Show or email it to the guest — they sign in to the Convene app
   with that email + password.
5. No free bed in that category → `409` `no beds available for the requested category`.

Response (`data`):

```json
{
  "id": "01a105c6-a684-7488-898b-ac4228956f52",
  "status": "PENDING",
  "source": "PARTNER",
  "room": {
    "id": "…",
    "pool_id": "…",
    "pool_name": "Hostel Beta",
    "pool_location": "South Gate",
    "number": "D1",
    "floor": "G",
    "capacity": 2,
    "category": {
      "gender": "FEMALE",
      "sharing": true,
      "ac": true,
      "attached_bathroom": true
    }
  },
  "guest": {
    "user_id": "…",
    "name": "Jane Doe",
    "email": "jane@example.com",
    "phone": "+91 98765 43210",
    "gender": "FEMALE"
  },
  "registration_transaction_ids": ["reg_txn_123", "reg_txn_124"],
  "partner_ref": "acm-reg-7781",
  "check_in_at": "2026-12-01T00:00:00Z",
  "check_out_at": "2026-12-03T00:00:00Z",
  "expires_at": "2026-10-05T09:12:44Z",
  "allotted_at": "2026-10-04T09:12:44Z",
  "updated_at": "2026-10-04T09:12:44Z",
  "provisional_password": "k9Qx…"
}
```

**Persist `id`.** You need it for verify and re-sync.

```bash
curl -sS -X POST \
  -H "X-Api-Key: $CONVENNE_PARTNER_KEY" \
  -H "Content-Type: application/json" \
  -d @allocate.json \
  "$BASE/allocations"
```

---

## 3. Verify — confirm after payment

```
POST /allocations/{id}/verify
```

`200` on success.

```json
{
  "transaction_id": "pay_txn_991",
  "amount": 2400.00,
  "paid_at": "2026-10-04T09:40:10Z"
}
```

`transaction_id` is required. `amount` and `paid_at` are optional
(`paid_at` defaults to now).

| Current state | Result |
| --- | --- |
| `PENDING`, not expired | `200` → `CONFIRMED`; `payment` + `confirmed_at` set |
| `CONFIRMED`, same `transaction_id` | `200` unchanged (safe retry) |
| `CONFIRMED`, different `transaction_id` | `409` |
| `EXPIRED` (TTL passed) | `409` `hold expired; the bed has been released` — allocate again |
| unknown id, or not a partner allocation | `404` |

Confirmed response adds:

```json
{
  "status": "CONFIRMED",
  "payment": {
    "transaction_id": "pay_txn_991",
    "amount": 2400,
    "paid_at": "2026-10-04T09:40:10Z"
  },
  "confirmed_at": "2026-10-04T09:40:12Z"
}
```

```bash
curl -sS -X POST \
  -H "X-Api-Key: $CONVENNE_PARTNER_KEY" \
  -H "Content-Type: application/json" \
  -d '{"transaction_id":"pay_txn_991","amount":2400}' \
  "$BASE/allocations/$ALLOCATION_ID/verify"
```

---

## 4. Lookup by email

```
GET /allocations?email=jane@example.com
```

`200` with `{ "allocations": [ … ] }` — the live (`PENDING` unexpired /
`CONFIRMED`) stay for that email, including staff-created ones
(`source: "STAFF"`). At most one live row (one booking per email). URL-encode
the address.

- No live stay → `200` with `"allocations": []` (not 404).
- Missing / invalid `email` → `400`.

```bash
curl -sS \
  -H "X-Api-Key: $CONVENNE_PARTNER_KEY" \
  "$BASE/allocations?email=jane%40example.com"
```

## 5. Re-sync by allocation id

```
GET /allocations/{id}
```

`200` with the same DTO, `404` if unknown or not a partner allocation.
Read-only. A lapsed hold is reported as `EXPIRED` even before the next write
sweeps the row.

---

## Rules you can rely on

- Hold TTL is **24 hours** (`expires_at` is authoritative). There is no cron —
  those nights are free the moment `expires_at` passes.
- Pay before `expires_at`. A late verify is `409`; allocate again (room may change).
- **One live allotment per email**, system-wide (staff or partner). Sequential
  nights for the same Gmail are not a second booking.
- Allocate and verify are **idempotent** for the same request / same payment txn.
- Cancellation, refunds, and mid-stay category change are not built yet.

---

## Status codes

| HTTP | `error.code` | When |
| --- | --- | --- |
| `200` / `201` | — | success |
| `400` | `ERR_CODE_INVALID_REQ` | missing / invalid fields, bad gender, bad dates, blank txn ids |
| `401` | `ERR_CODE_API_KEY_INVALID` | missing or wrong `X-Api-Key` |
| `404` | `ERR_CODE_RESOURCE_NOT_FOUND` | unknown allocation id |
| `409` | `ERR_CODE_RESOURCE_CONFLICT` | no beds in that window, email already allotted, hold expired, different payment txn |
| `503` | — | keys not configured on the server |

`409` `description.data` shapes:

```json
{ "allocation_id": "…", "status": "PENDING" }
```

```json
{ "category": { "gender": "MALE", "sharing": true, "ac": true, "attached_bathroom": true } }
```

```json
{ "allocation_id": "…", "status": "EXPIRED", "expired_at": "2026-10-04T07:18:47Z" }
```

---

## Suggested client flow

1. `GET /availability` with the guest's four prefs **and** `check_in` / `check_out`. If `available` is false, stop.
2. `POST /allocations` with guest + prefs + registration txn ids + stay dates.
3. Store `data.id` and `data.expires_at`. If `provisional_password` is present, deliver it to the guest.
4. Collect payment on your side **before** `expires_at`.
5. `POST /allocations/{id}/verify` with your payment `transaction_id`.
6. On `409` expired → start over from step 1. On `409` already allotted → show `description.data`.
7. Retries of steps 2 and 5 with the same payload are safe.
