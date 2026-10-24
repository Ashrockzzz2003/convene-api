---
name: registered-desk
description: Read ACM Compute registrants and registration revenue. Use for paid, pending, who registered, or how much the conference earned.
---

# Registered desk

`list_registrations` returns ACM Compute registrants. `status=pending` has not finished payment. `status=done` has. `q` matches a name or email. A `stay` object is present only when a bed allotment already exists. An empty stay does not mean you should create one.

`get_revenue` is the income source for the finance pool. Use `earned.amount_with_gst`. That number is whole rupees and already includes GST. Ignore failed payments. Do not add accommodation or procurement figures into this total.

Sync is a write. You cannot run it. If the list looks stale, say a person with staff write has to sync from the desk.
