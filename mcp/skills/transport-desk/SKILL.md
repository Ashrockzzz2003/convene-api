---
name: transport-desk
description: Read transport requests and notification history. Use for pickups, drops, or whether a guest was notified.
---

# Transport desk

`list_transport` is the desk queue. `status` is `OPEN`, `COMPLETED`, or `CANCELLED`. `get_transport` is one request. `get_my_transport` is the logged-in guest's own request.

`list_transport_notifications` shows what was already sent. It does not send mail or push. Allotting a vehicle and sending a notification are writes, and this MCP cannot do them.
