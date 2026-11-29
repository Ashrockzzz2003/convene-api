# Convene MCP

Streamable HTTP MCP for the Convene API. `POST /mcp` serves staff reads and HITL-gated writes. The caller authenticates with `Authorization: Bearer <convene_session>` (the `convene_session` cookie value from login).

| | URL |
| --- | --- |
| Dev | `https://convene-api-u4i6xemyda-uc.a.run.app/mcp` |
| Prod | `https://convene-api-prod-u4i6xemyda-uc.a.run.app/mcp` |

`initialize` and `tools/list` need no session. A tool call without a bearer returns an error. HTTP 401 means the session is missing or expired. HTTP 403 means that person cannot see the desk.

## Read tools (`GET`)

Read tools execute directly against the Convene API. Path parameters are top-level strings and filters go in `arguments.query`.

```sh
curl -sS https://convene-api-prod-u4i6xemyda-uc.a.run.app/mcp \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H 'Authorization: Bearer <cookie value>' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"whoami","arguments":{}}}'
```

## Write tools (strict HITL approval)

Write tools (`POST`, `PATCH`, `PUT`) are enabled for staff desks **except** Registrations (`/users/*`) and Accommodations (`/accommodation/*`), which are hard-blocked. `DELETE` operations are excluded from MCP and remain UI-only.

Calling a write tool **never executes the mutation directly**:

1. MCP calls `POST /api/v1/aiaction/propose` with `summary`, optional `context_link` (also accepted via `X-Convene-Context-Link` header), and the frozen request payload.
2. Postgres stores a permanent `ai_action` audit row in `PENDING` state (15-minute TTL) and returns an `approval_url`.
3. MCP exposes **no** approve or reject tools. A human must approve in Convene Studio (`POST /api/v1/aiaction/{id}/approve`), which requires the browser `convene_session` cookie (Bearer tokens are rejected).
4. Once approved by the proposer, Convene atomically claims the action and executes the frozen write once under their session, recording the response in the audit log. Check status via `get_ai_action` or `list_ai_actions`.

Google AI Studio registers it as `mcp_server` with name `convene` and the URL above. The server name must be lowercase.

`just mcp` serves the same endpoint at `http://127.0.0.1:8090/mcp` and calls `http://127.0.0.1:8080/api/v1`. Set `CONVENE_BASE_URL` to point it at dev or prod instead.
