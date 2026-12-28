# Architecture

One Go process, three HTTP servers, one PostgreSQL database. The Admin site is React (Vite) built into static files, served on the Admin port.

| Server | Address setting | Authentication |
|---|---|---|
| Public | `PUBLIC_ADDR` | Player access token |
| Admin | `ADMIN_ADDR` | Session cookie, plus the `X-Requested-With` header for data-changing requests |
| Internal | `INTERNAL_ADDR` | SECRET_KEY |

## Folders

| Path | Content |
|---|---|
| `cmd/account` | Entry point, `-healthcheck` flag |
| `internal/app` | The only place that wires modules, mounts routes and runs servers |
| `internal/platform` | Infrastructure: `config`, `httpx`, `fault`, `postgres`, `security`, `ratelimit`, `validate` |
| `internal/<module>` | One feature |
| `migrations` | Schema, embedded in the binary |
| `web/admin` | Admin site |
| `test` | API tests against a real PostgreSQL |

## Modules

| Module | Responsibility |
|---|---|
| `player` | Profiles, `user_data` |
| `auth` | Registration, sign-in, sessions, guests, social linking, email, account deletion |
| `social` | Provider configuration, Google, Facebook and Apple token verification |
| `mailer` | SMTP configuration, sending mail |
| `game` | Game catalogue |
| `ban` | Bans |
| `verify` | `/internal/users/authenticate`, `/internal/users/authenticate/batch` |
| `admin` | Admin accounts, sessions, permissions |
| `servicekey` | SECRET_KEY |
| `settings` | Configuration changeable at runtime |
| `audit` | Audit log |

## Wiring rules

- A module owns its tables. To use another module's data, it declares an interface on the consumer side (for example `auth.Players`, `auth.Bans`) and `internal/app` passes in the implementation.
- `platform/` does not import business modules.
- Business errors are `*fault.Error` (unaware of HTTP); `httpx.Error` turns them into a status and envelope. Other errors are logged and returned as `INTERNAL_ERROR`.
- Transactions travel with `context`: `db.InTx` opens one, and every store calling `db.Q(ctx)` joins it, even across modules.

## Invariants to keep

- Store only hashes of tokens, keys and email codes; passwords are hashed with Argon2id. Secrets that must be read back are encrypted with AES-256-GCM.
- Every sign-in method creates its session through `auth.Service.open`, so archived accounts are blocked in one place.
- When changing sign-in methods, call `LockForUpdate` at the start of the transaction, before locking other tables, to avoid deadlocks and lost updates.
- Count an attempt **before** checking the password so parallel requests cannot slip through together.
