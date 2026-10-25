---
name: registered-desk
description: Read ACM Compute registrants and registration revenue. Use for paid, pending, who registered, or how much the conference earned.
---

# Registered desk

`list_registrations` returns ACM Compute registrants. `status=pending` has not finished payment. `status=done` has. `q` matches a name or email. A `stay` object is present only when a bed allotment already exists. An empty stay does not mean you should create one.

`get_revenue` is the income source for the finance pool. Amounts are whole rupees.

- Conference total, GST included, is `earned.amount_with_gst`. Failed payments are in `failed` and are not income.
- Who paid what is `receipts`. Each row has `name`, `email`, `purpose`, `amount`, `gst`, and `amount_with_gst`. Use `purpose=registration` for a conference fee. Do not price a person from `registration_by_category` or from their category on `list_registrations`.
- `registration_by_category` is only the category totals.
- Do not add procurement figures into this total. Stay payments are `purpose=accommodation` on the same receipt list, not part of the registration-fee total.

Sync is a write. You cannot run it. If the list looks stale, say a person with staff write has to sync from the desk.
