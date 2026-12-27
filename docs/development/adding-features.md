# Adding features

## Adding a route

1. Write the business logic in the module's service; return `*fault.Error` for user errors.
2. Register the route in the module's `Register…` function (pattern `"GET /api/v1/..."`). SQL always uses parameters; take the user ID from `httpx.ActorFrom`, never from the request.
3. Wrap it in the right guard:

| Audience | Guard |
|---|---|
| Player | `auth.Service.Guard` (valid token, not banned). `session` when banned players may still call it |
| Admin | `guard.Read`, `guard.Write`, `guard.ManageKeys` |
| Game service | `servicekey.Service.Guard` |

4. Read the body with `httpx.Decode`; reply with `httpx.OK`, `httpx.Created`, `httpx.Error`.
5. Call `audit.Record` for admin actions.
6. Add tests in `test/`.

For a player or `/internal` route, update **at the same time** the list in `web/admin/src/pages/ApiUrls.tsx` and the [client](../api/client/README.md) or [service](../api/service/README.md) docs: the API's own page, `endpoints.md`, `errors.md`. `/internal` is mounted only on the internal mux.

## Adding a module

1. Create `internal/<module>/` with `NewService` and a `Register…` function.
2. Declare, inside this module, interfaces for what it needs from other modules.
3. Wire it in `Build` in `internal/app/app.go`.

Do not create `utils` or `common` packages.

## Adding an error code

Add the constant in `internal/platform/fault/codes.go` and record it in the error table of whoever receives it: [client](../api/client/errors.md), [service](../api/service/errors.md) or [Admin](../admin.md#admin-api-error-codes). Changing the value of an existing code breaks the API contract.

## Changing authenticate

`/internal/users/authenticate` must keep its [published contract](../api/service/authenticate-user.md): the services that call it depend on it.

## Admin site

The web only displays and calls the API; permissions and business rules live in the API. The interface uses a light theme, English, switches instead of checkboxes, collapsible cards, one card per row. Declare new pages in `web/admin/src/main.tsx`.
