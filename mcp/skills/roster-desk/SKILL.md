---
name: roster-desk
description: Read the staff directory and staff duty allotments. Use for who works which desk or which org a person belongs to.
---

# Roster desk

`list_staff` and `get_staff` are the directory. `q` matches name or email. `org_id` limits one organisation.

`list_staff_allotments` and `get_staff_allotment` are duty assignments. `mine=true` returns the caller's own duties.

You cannot create, edit, or remove a staff user or an allotment. If `demo_password` is true, that person is still on the shared demo password until they reset it. Do not reveal a provisional password unless the tool response included one for a user this caller is allowed to see, and do not repeat it unprompted.
