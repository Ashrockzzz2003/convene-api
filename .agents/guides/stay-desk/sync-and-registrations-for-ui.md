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
      },
      "complimentary_stay": {
        "check_in_at": "2026-12-16T00:00:00Z",
        "check_out_at": "2026-12-20T00:00:00Z"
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
- `complimentary_stay` is ACM Compute arrival/departure on the winning registration category. It is not a Stay allotment and does not create a bed. Omitted when either date is missing.

| HTTP | When |
| --- | --- |
| 401 | no / expired session |
| 403 | guest / no desk membership |
| 400 | `status` is not `pending` or `done` |
| 503 | ACM Compute DSN not configured |

---

## 2. Revenue

`GET /users/revenue`

Live totals from ACM Compute `payment`. Amounts are whole INR rupees. **Earned** is `txn_status = succeeded` only. Failed attempts are reported separately and are not included in `earned`.

Stay beds are still partner allotments. Accommodation **money** is the succeeded `purpose = accommodation` payments, not Convene inventory.

**200 `data`**

```json
{
  "currency": "INR",
  "earned": { "payments": 26, "amount": 146575, "gst": 22590, "amount_with_gst": 169165 },
  "by_purpose": [
    { "purpose": "registration", "payments": 19, "amount": 125500, "gst": 22590, "amount_with_gst": 148090 },
    { "purpose": "accommodation", "payments": 7, "amount": 21075, "gst": 0, "amount_with_gst": 21075 }
  ],
  "registration_by_category": [
    { "category": "Working Group", "payments": 7, "amount": 31500, "gst": 5670, "amount_with_gst": 37170 }
  ],
  "receipts": [
    {
      "purpose": "registration",
      "category": "Paper Authors – International",
      "name": "Grace Hopper",
      "email": "grace@example.com",
      "phone": "+91…",
      "transaction_id": "COMPUTE26-REG-…",
      "amount": 17500,
      "gst": 3150,
      "amount_with_gst": 20650,
      "paid_at": "2026-10-20T08:12:00Z"
    },
    {
      "purpose": "accommodation",
      "category": "Working Group",
      "name": "Ada Lovelace",
      "email": "ada@example.com",
      "transaction_id": "COMPUTE26-STAY-…",
      "amount": 3000,
      "gst": 0,
      "amount_with_gst": 3000,
      "paid_at": "2026-10-18T04:00:00Z"
    }
  ],
  "failed": { "payments": 7, "amount": 43000, "gst": 7740, "amount_with_gst": 50740 }
}
```

`receipts` is one row per **succeeded** payment, newest `paid_at` first. This is who the money came from. Failed attempts stay in `failed` and are not listed here.

`category` is the user type to filter on. For a registration payment it is the registration category (the fee that was paid). Accommodation payments have no registration row, so `category` is that user's profile category. One person who paid both appears twice, once per purpose. `phone` is omitted when empty.

Same access as the registration list (`staff.read`). 401 / 403 / 503 as in section 1.

---

## 3. Registration sync

`POST /users/sync`

No body. No `dry_run`. Re-reads ACM Compute and returns the roster plus the same revenue payload as `GET /users/revenue`. Nothing is copied into a Convene table. Both calls read Neon at request time.

**200 `data`**

```json
{
  "pending": 1,
  "done": 8,
  "total": 9,
  "registrations": [],
  "revenue": {
    "currency": "INR",
    "earned": { "payments": 26, "amount": 146575, "gst": 22590, "amount_with_gst": 169165 },
    "by_purpose": [],
    "registration_by_category": [],
    "receipts": [],
    "failed": { "payments": 7, "amount": 43000, "gst": 7740, "amount_with_gst": 50740 }
  }
}
```

`revenue` matches section 2, including `receipts`. Desk members with only `staff.read` cannot sync; they use `GET /users/revenue`.

Does **not** create, confirm, or free rooms. After sync, you can use `registrations` and `revenue` from this response, or refetch the two GETs.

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
