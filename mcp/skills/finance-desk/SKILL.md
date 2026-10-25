---
name: finance-desk
description: Read the registration-revenue pool and procurement spends. Use for available money, dispatched money, bills, or a spend's status.
---

# Finance desk

Start with `procurement_summary` for the conference pool, then `list_procurements` or `get_procurement` for one spend.

Money:

- Summary fields `income_rupees`, `available_rupees`, `pending_dispatch_rupees`, and `dispatched_rupees` are whole rupees.
- `income_rupees` comes from `get_revenue` `earned.amount_with_gst`.
- A person's payment is a row in `get_revenue` `receipts` (`name`, `email`, `amount_with_gst`). Category totals are not a per-person fee.
- `available_rupees` is income minus what has already been dispatched. Pending dispatch is still available.
- Spend fields `amount_cents`, `dispatched_cents`, `pending_dispatch_cents`, and `receipt_total_cents` are paise. 100 paise is one rupee.

Status:

- `settlement` is `none`, `pending_dispatch`, `partially_dispatched`, or `dispatched`.
- `bill_coverage` is separate: `none`, `partial`, `full`, or `over`. A full bill does not by itself mean the money was dispatched.

You can read bills, versions, comments, and timelines. You cannot dispatch, undispatch, approve, reject, cancel, or edit a spend from this MCP.
