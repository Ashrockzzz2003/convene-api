---
name: add-api
description: >-
  Add a new Convene HTTP service or a new route on an existing service
  (controller, service, datarepo, models, routegen, errorgen). Use when the
  user asks to add an API, endpoint, route, handler, controller, or mount a
  domain such as events, finance, or auth.
---

# Add an API or route

Read [DESIGN.md](../../../DESIGN.md) if the layout is unclear. Do not edit generated files by hand.

## Decide which workflow

- **New service** (new mount like `/api/v1/events`): follow **New service**.
- **New endpoint** on `auth` or `devutil` (or another already-mounted service): follow **New route**.

The route generator requires:

- package path `internal/service/{name}` with `NewService(ds *datarepo.DataStore, log *logger.Logger)`
- package path `internal/controller/{name}` with `NewController(log, srv)` and `ConfigRouter()`
- `{name}` matching the key in `config/api/config.toml` `[routes.services]`

`GET /health` is reserved on every service. Do not register it.

## New service

Copy the `auth` or `devutil` shape.

1. Add the service key in `config/api/config.toml`:

   ```toml
   [routes.services]
   events = "ENABLED"
   ```

   Use `DISABLED` until the packages compile, then flip to `ENABLED` before `just routegen`.

2. Create (skip any layer that already exists for this domain; reuse `internal/datarepo/{name}` stubs):

   - `internal/models/{name}/` — request types with `Validate() error`
   - `internal/service/{name}/` — `Service` interface, `NewService`, implementations
   - `internal/controller/{name}/` — `Controller`, `NewController`, `ConfigRouter`, handlers
   - `internal/datarepo/{name}/` — `DataRepo` interface + impl (stubs already exist for several domains)

3. Add `DataStore.Get{Name}Repo()` in `internal/datarepo/extensions.go` if the service needs persistence.

4. Add log namespaces in `internal/literals/namespaces.go` (`Service*`, `Repo*`, `Router*`).

5. `just routegen` — regenerates `internal/api/routeTree.gen.go`. The template always wires `NewService` then `NewController`.

6. `go build ./cmd/api`

## New route (existing service)

1. Add a model in `internal/models/{service}/` with `Validate() error` when the handler has a JSON body.
2. Add a service method and implementation under `internal/service/{service}/`.
3. Persistence: search `internal/infra/db/queries/` and `internal/datarepo/` first. Reuse an existing sqlc query or datarepo method. If a query is almost right, widen it and map the subset in Go. Only add SQL when nothing covers the row. New SQL goes in the table/domain file under `internal/infra/db/queries/` (not a new file per endpoint); then `sqlc generate`. Name queries after the data access, not the handler.
4. Add `ctrl_*.go` and register the path in `ConfigRouter` (`internal/controller/{service}/routes.go`).
5. Use `request.Validate[T]` only for JSON bodies. Do not use it on GET-with-no-body handlers.
6. Return JSON with `c.resp.HTTPSuccess` / `c.resp.HTTPFail`. Map failures through `internal/custerr` (see **Errors**).

Example handler pattern (login):

```go
req, err := request.Validate[*models.LoginRequest](w, r, ctx, c.log, c.resp)
if err != nil {
    return
}
resp, err := c.srv.LoginWithEmailPassword(ctx, *req)
if err != nil {
    c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
    return
}
c.resp.HTTPSuccess(r, w, http.StatusOK, payload)
```

## Errors

To add a catalogued error:

1. Edit YAML under `config/errors/` (`err_kind.yaml` and/or `err_code_*.yaml`).
2. `just errorgen`
3. Use the generated names in `internal/custerr`.

Do not invent parallel error types in controllers.

## Database

If the route needs schema changes, follow [change-schema](../change-schema/SKILL.md). Get user confirmation before `just newmig` apply (`just migup`).

Do not duplicate queries. Login and email-resend both use `GetUserIdentityByEmailForUpdate`; eligibility is decided in the datarepo, not with a second `JOIN`. Shared token/session construction belongs in `service_helpers.go`.

## After the code compiles

Run [test-local](../test-local/SKILL.md): rebuild, hit the new path with `Content-Type: application/json`, and add or update a Bruno request in `convene-api-collection` if the user wants the collection updated.
