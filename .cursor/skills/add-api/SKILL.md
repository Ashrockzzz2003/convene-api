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

`GET /health` is reserved on every service. Do not register it. Keep `RequireAccess` on route-level middlewares only so `/health` stays public.

## File layout (required)

Mirror **venue** / **auth** — one operation per file, not a single `handlers.go` / `impl_crud.go`.

### Controller (`internal/controller/{name}/`)

| File | Contents |
| --- | --- |
| `ctrl.go` | `Controller`, `NewController` |
| `routes.go` | `ConfigRouter` |
| `ctrl_{op}.go` | One handler per file (`ctrl_list.go`, `ctrl_create.go`, …) |
| `helpers.go` | Optional domain-only helpers |

### Service (`internal/service/{name}/`)

| File | Contents |
| --- | --- |
| `service.go` | `Service` interface |
| `impl.go` | `NewService`, `Stop`, shared deps (e.g. `AuthService()`) |
| `service_helpers.go` | Shared authorize / map DTO helpers |
| `impl_{op}.go` | One method implementation per file |

### Models (`internal/models/{name}/`)

- JSON body types with `Validate() error`
- **Path / query parsing lives here**, not in the controller — e.g. `ParseVenueID`, `ParseListVenuesQuery`
- Controllers only call those parsers and map parse errors to `ERR_CODE_INVALID_REQ`

## Handler pattern

```go
func (c *Controller) getThing(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context() // create once; pass ctx to Validate / service
    principal, ok := middleware.RequirePrincipal(w, r, c.resp)
    if !ok {
        return
    }

    id, err := models.ParseThingID(chi.URLParam(r, "id"))
    if err != nil {
        c.resp.HTTPFail(r, w, err.Error(),
            custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST))
        return
    }

    resp, err := c.srv.GetThing(ctx, principal, id)
    if err != nil {
        c.resp.HTTPFail(r, w, literals.FailedToProcessReq, err)
        return
    }
    c.resp.HTTPSuccess(r, w, http.StatusOK, resp)
}
```

Rules:

- Use `middleware.RequirePrincipal` — do not copy-paste `PrincipalFromContext` + unauthorized fail in every handler.
- Bind `ctx := r.Context()` once per handler and propagate it (do not call `r.Context()` repeatedly).
- JSON bodies: `request.Validate[*models.…](w, r, ctx, c.log, c.resp)` only.
- Session-gated routes that need ACL: `RequireAccess(..., c.srv.AuthService(), …)` when the domain service exposes `AuthService() auth.Service` (compose `auth.NewService` inside domain `NewService`).

## New service

1. Add the service key in `config/api/config.toml`:

   ```toml
   [routes.services]
   events = "ENABLED"
   ```

   Use `DISABLED` until the packages compile, then flip to `ENABLED` before `just routegen`.

2. Create layers (skip stubs that already exist; reuse `internal/datarepo/{name}`):

   - `internal/models/{name}/`
   - `internal/service/{name}/` — layout above
   - `internal/controller/{name}/` — layout above
   - `internal/datarepo/{name}/`

3. Add `DataStore.Get{Name}Repo()` in `internal/datarepo/extensions.go` if needed.

4. Add log namespaces in `internal/literals/namespaces.go` (`Service*`, `Repo*`, `Router*`).

5. `just routegen` — regenerates `internal/api/routeTree.gen.go`.

6. `go build ./cmd/api`

## New route (existing service)

1. Model: body `Validate()` and/or path/query parse helpers under `internal/models/{service}/`.
2. Service: new `impl_{op}.go` (+ interface method in `service.go`).
3. Persistence: reuse sqlc / datarepo; widen existing queries instead of near-duplicates. New SQL in the table/domain file under `internal/infra/db/queries/`; then `sqlc generate`. Name queries after table access, not the HTTP handler.
4. Controller: new `ctrl_{op}.go` + register in `ConfigRouter`.
5. Return JSON with `c.resp.HTTPSuccess` / `c.resp.HTTPFail`. Map failures through `internal/custerr`.

## Errors

1. Edit YAML under `config/errors/` (`err_kind.yaml` and/or `err_code_*.yaml`).
2. `just errorgen`
3. Use generated names in `internal/custerr`.

Do not invent parallel error types in controllers.

## Database

If the route needs schema changes, follow [change-schema](../change-schema/SKILL.md). Get user confirmation before `just newmig` / `just migup`.

Do not duplicate queries. Shared token/session construction belongs in `service_helpers.go`.

## After the code compiles

Run [test-local](../test-local/SKILL.md): rebuild, hit the new path with `Content-Type: application/json`, and add or update a Bruno request in `convene-api-collection` if the user wants the collection updated.
