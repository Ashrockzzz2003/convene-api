# Convene MCP

This is the read-only tool server for Convene. Google AI Studio custom agents call `POST /mcp` on the Convene API. The agent answers as the staff member in the `Authorization` header. It cannot create, edit, approve, or send anything.

`cmd/mcp` serves the same endpoint on port 8090 when you want it beside a local API. It does not have its own database.

## Convene

Convene is the operations API for the ACM Compute conference. Staff use it to run the event. Guests see their own stay and transport. A separate registration system (ACM Compute) is the source of who paid. Convene reads that list and the money that came in. Beds are allocated by the registration partner, not by this agent.

People belong to organisations (finance, stay, transport, and the rest). A role on that organisation decides what they can see. The agent does not get a special account. It uses the signed-in person's session, so a question they are not allowed to answer comes back as HTTP 403.

The desks:

| Desk | What it is |
| --- | --- |
| Registered | Who registered, whether payment is done, and registration revenue. |
| Finance | Approved spends against that revenue: what is still to dispatch, what is already dispatched, and the bills. |
| Stay | Room pools, rooms, and the caller's own stay. |
| Transport | Pickup and drop requests, and the history of notifications already sent. |
| Program | Venues, events, posters, and status updates. |
| Roster | Staff directory and who is allotted to a duty. |
| App | Whether the mobile app should update. |

Status updates are the short notes a desk wrote on a venue, event, poster, room, pool, or transport request. They carry a category (info, warning, blocker, finance, accommodation, transport) and a severity. Use them when someone asks what is going on.

Money has two units. Registration income and the pool summary are whole rupees. A spend, a bill, and a dispatch amount are paise (100 paise = ₹1). Income for the pool is `earned.amount_with_gst` from registration revenue. That figure already includes GST. Failed payments are not income. Available money is income minus what has already been dispatched. Money that is only pending dispatch is still available.

`settlement` on a spend is `none`, `pending_dispatch`, `partially_dispatched`, or `dispatched`. `bill_coverage` is separate: `none`, `partial`, `full`, or `over`. A bill that matches the spend does not by itself mean the money was dispatched.

## What this MCP can do

Forty-four GET tools, one per staff read. Each tool returns the API JSON unchanged, prefixed with the HTTP status:

```text
HTTP 200
{"data":{...}}
```

The agent must quote those figures. It must not invent a rupee amount, a name, or a bed.

### Identity

| Tool | Use |
| --- | --- |
| `whoami` | The signed-in person, email, and org memberships (`org_id`, `org_slug`, `role`). Call this first. |

### Registered

| Tool | Use |
| --- | --- |
| `list_registrations` | Registrants. Query `q` (name or email) and `status` (`pending` or `done`). A `stay` object is present only when a bed is already allotted. |
| `get_revenue` | Conference total is `earned.amount_with_gst`. Each payer is a `receipts` row (`name`, `email`, `amount_with_gst`). Category totals are not a per-person fee. |

### Finance

| Tool | Use |
| --- | --- |
| `procurement_summary` | Pool in whole rupees: `income_rupees`, `available_rupees`, `pending_dispatch_rupees`, `dispatched_rupees`. |
| `list_procurements` | Spends this person can see. Amounts are paise. |
| `get_procurement` | One spend, including settlement and bill coverage. |
| `list_procurement_bills` | Bills on one spend. |
| `get_bill` | One bill. |
| `list_bill_versions` | Uploaded versions of a bill. |
| `get_bill_version` | One version. |
| `list_procurement_comments` | Comments on a spend. |
| `list_procurement_timeline` | Activity on a spend. |
| `list_bill_timeline` | Activity on a bill. |

### Stay

| Tool | Use |
| --- | --- |
| `list_stay_pools` | Pools. |
| `get_stay_pool` | One pool. |
| `list_stay_rooms` | Rooms in a pool. |
| `get_stay_room` | One room and its allotments. |
| `get_my_stay` | The signed-in person's own stay. |

### Transport

| Tool | Use |
| --- | --- |
| `list_transport` | Desk queue. Query `status` (`OPEN`, `COMPLETED`, `CANCELLED`) and `org_id`. |
| `get_transport` | One request. |
| `get_my_transport` | The signed-in guest's own request. |
| `list_transport_notifications` | What was already sent. This does not send anything. |

### Program

| Tool | Use |
| --- | --- |
| `list_venues` | Venues. Query `org_id`. `include_hidden=true` only when hidden venues were asked for. |
| `get_venue` | One venue. |
| `list_events` | Events. Query `venue_id`. |
| `get_event` | One event. |
| `list_event_speakers` | Speakers on an event. |
| `list_event_registrations` | Sign-ups for that event. These are not the ACM Compute registrants. |
| `list_event_entries` | Entries on an event. |
| `list_posters` | Posters. Query `venue_id`, `event_id`, `status`, `poster_type`, `audience_type`, `q`. |
| `get_poster` | One poster. |
| `search_poster_people` | People search. Query `q`. |
| `list_poster_comments` | Comments. |
| `list_poster_timeline` | Activity. |
| `list_poster_versions` | Versions. |
| `get_poster_version` | One version. |
| `download_poster_attachment` | Download details, sometimes a URL. The agent does not upload a file. |
| `list_status_updates` | Desk notes. Pass `org_id`, or `target_type` and `target_id` together. |
| `get_status_update` | One note. |
| `check_app_release` | Query `platform` (`android` or `ios`) and `version_code`. |

### Roster

| Tool | Use |
| --- | --- |
| `list_staff` | Directory. Query `q` and `org_id`. |
| `get_staff` | One person. |
| `list_staff_allotments` | Duties. Query `org_id`, `target_type`, `target_id`, `venue_id`. `mine=true` is the caller. |
| `get_staff_allotment` | One duty. |

Status update targets are `venue`, `event`, `poster`, `accommodation_pool`, `accommodation_room`, and `transport_request`. Take `org_id` from `whoami` memberships. Take a target id from the desk list (the venue, event, room, or transport request) before asking for notes on that one thing.

## How a tool call is shaped

Path parameters are top-level strings. Filters go in `query`. There is no body.

Registrants who have paid:

```json
{ "query": { "status": "done", "q": "ada" } }
```

One spend:

```json
{ "id": "0198c2d0-0000-7000-8000-000000000042" }
```

Status notes for the caller's finance org:

```json
{ "query": { "org_id": "0198c2d0-0000-7000-8000-000000000099" } }
```

Notes on one event:

```json
{ "query": { "target_type": "event", "target_id": "0198c2d0-0000-7000-8000-0000000000aa" } }
```

## What it will not do

Writes are not tools. If someone asks to sync registrations, dispatch money, approve a spend, allot a bed or a vehicle, send a notification, comment, or edit a record, the agent says it cannot and stops.

Also out of this server:

- Login, registration, and password reset. The person is already signed in.
- The partner stay API (`/accommodation/partner/*`). That identity is an API key, not the staff member.
- Health probes and file uploads. A download tool may return a URL. The agent does not hold the file bytes.

Registration sync does not create beds. An empty `stay` on a registrant means no allotment is linked yet.

## Connect it

The MCP is an HTTP endpoint, `POST /mcp`. Google AI Studio custom agents call that URL. Streamable HTTP is the transport they support. Stdio is not.

The same endpoint is mounted on the Convene API, and `just mcp` also serves it on port 8090 for a local process. Both forward `Authorization: Bearer` to the API as that staff member. `CONVENE_SESSION` is only a fallback when the request has no Authorization header.

| Variable | Meaning |
| --- | --- |
| `CONVENE_BASE_URL` | API prefix the tools call. Default `http://127.0.0.1:8080/api/v1`. Dev is `https://convene-api-u4i6xemyda-uc.a.run.app/api/v1`. |
| `CONVENE_MCP_ADDR` | Listen address for `just mcp`. Default `:8090`. |
| `CONVENE_SESSION` | Optional fallback session. Prefer the request header. |

The login JSON does not include the token. Read `convene_session` from `Set-Cookie`.

```sh
curl -sS -D - -o /dev/null \
  -H 'Content-Type: application/json' \
  -d '{"email":"<staff email>","password":"<password>"}' \
  https://convene-api-u4i6xemyda-uc.a.run.app/api/v1/auth/login
```

Call a tool:

```sh
curl -sS https://convene-api-u4i6xemyda-uc.a.run.app/mcp \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H 'Authorization: Bearer <cookie value>' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"whoami","arguments":{}}}'
```

`initialize` and `tools/list` do not need the bearer. A tool call without it returns an error. Do not log or commit the token.

### Google AI Studio

Register the server on an Antigravity interaction. The server name must be lowercase. The URL must be reachable from Google, so use the dev API, not `localhost`.

```javascript
import { GoogleGenAI } from "@google/genai";

const client = new GoogleGenAI({});

const interaction = await client.interactions.create({
  agent: "antigravity-preview-09-2026",
  input: "Who am I, and what is the registration revenue pool?",
  environment: "remote",
  tools: [{
    type: "mcp_server",
    name: "convene",
    url: "https://convene-api-u4i6xemyda-uc.a.run.app/mcp",
    headers: {
      Authorization: "Bearer <convene_session cookie>",
    },
  }],
}, { timeout: 300000 });

console.log(interaction.output_text);
```

Mount the files in `mcp/skills/` as `.agents/skills/.../SKILL.md` if you want the desk playbooks. The session expires. When tools return HTTP 401, sign in again and replace the header. HTTP 403 means this person cannot see that desk.

Dev accepts Bearer. Prod does not until this API is deployed there.

Local process, if you are not using the API's `/mcp` route:

```sh
just mcp
```

That listens on `http://127.0.0.1:8090/mcp` and calls the API on port 8080.

## Errors

| Result | Meaning |
| --- | --- |
| `HTTP 200` | The JSON is the answer. |
| `HTTP 401` | Session missing or expired. |
| `HTTP 403` | This person is not allowed. |
| `HTTP 400` | The query was rejected. Status updates need an org, or a target type and id together. |
| Tool text `read-only` | A body was sent. Drop it. |
| Tool text `unknown tool` | That action is not in this slice. |
