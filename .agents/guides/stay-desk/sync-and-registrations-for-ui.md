# Registration sync + list (UI handoff)

For Convene Studio. Backend is local-only for now — **not deployed to Cloud Run**.

Base URL: `{origin}/api/v1`  
Local: `http://localhost:8080/api/v1`

Session cookie is `convene_session` (`credentials: include`). POST bodies need `Content-Type: application/json`. GET does not.

Success envelope: `{ "data": { … }, "error": null }` — read fields from `data`.

---

## What this is

ACM Compute (Neon) is the source of conference registrations. **Registration sync** pulls that roster into the UI. It does **not** allocate beds.

Stay allotments are created by the **partner** (`POST /accommodation/partner/allocations` + verify). The list API only **joins** an existing live allotment onto a registration by email. If the partner has not allocated yet, `stay` is omitted.

`GET /staff` (People) is Convene staff accounts. Do not reuse People for this screen.

| Surface | Who | What |
| --- | --- | --- |
| **Registered** desk (`/users`) | Any desk member, general, or platform (`staff.read`) | List ACM Compute registrations |
| **Sync** on that desk | Org admins + general + platform (`staff.write`) | Re-read ACM Compute and return counts |

Stay stays on `/stay`. There is no Stay sync.

---

## 1. List registrations

`GET /users/registrations?q=&status=`

- `q` (optional): case-insensitive match on name, email, phone, category, status, or a registration transaction id.
- `status` (optional): `pending` or `done`. Omit for all.

**200 `data`**

```json
{
  "registrations": [
    {
      "email": "ada@example.com",
      "name": "Ada Lovelace",
      "phone": "+91…",
      "category": "Paper Authors (ACM)",
      "status": "done",
      "registration_transaction_ids": ["COMPUTE26-REG-…"],
      "stay": {
        "allotment_id": "uuid",
        "room_id": "uuid",
        "status": "CONFIRMED",
        "source": "PARTNER",
        "check_in_at": "2026-12-01T00:00:00Z",
        "check_out_at": "2026-12-05T00:00:00Z"
      }
    }
  ]
}
```

- Live read from ACM Compute. Refresh the list; it is not a Convene table.
- `status`: `pending` (ACM `pending`) or `done` (ACM `paid`).
- `registration_transaction_ids`: succeeded registration payments only. Pending people often have `[]`.
- `phone` omitted when empty.
- `stay` omitted when that email has no live Convene allotment (`PENDING` hold or `CONFIRMED`). Partner allocate/verify is what creates it.
- `stay.room_id` is a room UUID. Join against `GET /accommodation/pool` if the viewer has Stay access, to show pool + room number.

| HTTP | When |
| --- | --- |
| 401 | no / expired session |
| 403 | guest / no desk membership |
| 400 | `status` is not `pending` or `done` |
| 503 | ACM Compute DSN not configured |

---

## 2. Registration sync

`POST /users/sync`

No body. No `dry_run`. Re-reads ACM Compute (same source as the list) and returns counts plus the full roster, including `stay` joins.

**200 `data`**

```json
{
  "pending": 1,
  "done": 8,
  "total": 9,
  "registrations": []
}
```

Does **not** create, confirm, or free rooms. After sync, you can either use `registrations` from the response or refetch `GET /users/registrations`.

| HTTP | When |
| --- | --- |
| 401 | no / expired session |
| 403 | member without `staff.write` (desk members can list, not sync) |
| 503 | ACM Compute DSN not configured |

---

## Studio placement

- New sidebar desk **Registered** → `/users` (after Hub / Transport / Stay / … so it does not steal landing).
- Do **not** nest this under Stay.
- Badge: pending vs done. Optional stay line when `stay` is present.

---

## Curl (local)

```sh
# after login cookie
curl -sS 'http://localhost:8080/api/v1/users/registrations' \
  -H 'Cookie: convene_session=…'

curl -sS -X POST 'http://localhost:8080/api/v1/users/sync' \
  -H 'Content-Type: application/json' \
  -H 'Cookie: convene_session=…' \
  -d '{}'
```
