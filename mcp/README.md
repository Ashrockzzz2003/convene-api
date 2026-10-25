# Convene MCP

Read-only HTTP MCP for the Convene API. `POST /mcp` speaks Streamable HTTP. Each tool is one staff GET. The caller is the `Authorization: Bearer` session token, which is the `convene_session` cookie from login.

| | URL |
| --- | --- |
| Dev | `https://convene-api-u4i6xemyda-uc.a.run.app/mcp` |
| Prod | `https://convene-api-prod-u4i6xemyda-uc.a.run.app/mcp` |

`initialize` and `tools/list` need no session. A tool call without a bearer returns an error. HTTP 401 means the session is missing or expired. HTTP 403 means that person cannot see the desk.

```sh
curl -sS https://convene-api-prod-u4i6xemyda-uc.a.run.app/mcp \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H 'Authorization: Bearer <cookie value>' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"whoami","arguments":{}}}'
```

Path parameters are top-level strings. Filters go in `arguments.query`. There is no request body.

Google AI Studio registers it as `mcp_server` with name `convene` and the URL above. The server name must be lowercase.

`just mcp` serves the same endpoint at `http://127.0.0.1:8090/mcp` and calls `http://127.0.0.1:8080/api/v1`. Set `CONVENE_BASE_URL` to point it at dev or prod instead.
