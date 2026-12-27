# Configuration

The service reads its configuration from environment variables; restart after changing them. An empty variable uses the default. The addresses and ports in the tables below are only defaults: change them to suit your setup. Other pages write them as placeholders such as `<PUBLIC_PORT>`. With Docker Compose, set them in `.env` (sample: [`.env.example`](../../.env.example)).

Guest sign-in, how long deleted accounts are kept, email and social sign-in are configured on the Admin site and take effect at once: see [Sign-in and email](../admin/login-and-email.md).

## Docker Compose only

| Variable | Default | Meaning |
|---|---|---|
| `POSTGRES_DB` | `account` | Database name |
| `POSTGRES_USER` | `account_user` | Database user |
| `POSTGRES_PASSWORD` | required | Letters and digits only. Applies only when the database volume is first created |
| `PUBLIC_BIND`, `PUBLIC_PORT` | `0.0.0.0`, `8090` | Host address and port of the player API |
| `ADMIN_BIND`, `ADMIN_PORT` | `127.0.0.1`, `8091` | Same, for the Admin site |
| `INTERNAL_BIND`, `INTERNAL_PORT` | `127.0.0.1`, `8092` | Same, for `/internal` |

Compose passes into the container only the variables declared in `deploy/docker-compose.yml`; other variables in `.env` have no effect.

## Addresses and connections

| Variable | Default | Meaning |
|---|---|---|
| `DATABASE_URL` | required | PostgreSQL connection string. Compose builds it |
| `DB_MIGRATE_ON_START` | `true` | Run migrations at startup |
| `PUBLIC_ADDR` | `:8090` | Listen address of the player API |
| `ADMIN_ADDR` | `127.0.0.1:8091` | Listen address of Admin. `:8091` inside the container |
| `INTERNAL_ADDR` | `127.0.0.1:8092` | Listen address of `/internal`. `:8092` inside the container |
| `ADMIN_WEB_DIR` | `web/admin/dist` | Folder of the built Admin site. Preset in the Docker image |
| `PUBLIC_API_URL` | `http://localhost:8090` | External base URL: shown on the **API URLs** page and used in the data deletion status URL sent to Facebook |
| `INTERNAL_API_URL` | `http://localhost:8092` | Base URL that game services use, shown on **API URLs** |

The two `*_API_URL` variables do not change the listening ports. Compose derives their defaults from `PUBLIC_PORT` and `INTERNAL_PORT`. Every approved admin can see both addresses.

## Sessions and attempt limits

| Variable | Default | Meaning |
|---|---|---|
| `ACCESS_TOKEN_TTL_MIN` | `60` | Lifetime of a player access token in minutes |
| `REFRESH_TOKEN_TTL_DAYS` | `30` | Refresh token lifetime, counted again from each refresh |
| `ADMIN_SESSION_TTL_MIN` | `720` | Admin session, extended on each use |
| `LOGIN_MAX_FAILURES` | `5` | Password attempts per window (sign-in: per username and IP; current password: per account) |
| `LOGIN_WINDOW_SEC` | `900` | Length of that window in seconds |
| `RATE_LIMIT_IP_PER_MIN` | `30` | Authentication requests per IP per minute (register, sign-in, email, linking, account deletion) |

Numeric variables accept 1 to 1000000.

## Security and logging

| Variable | Default | Meaning |
|---|---|---|
| `ADMIN_INIT_USER` | `admin` (`.env.example` sets `admin_root`) | Root username: 3–64 characters of `a-z A-Z 0-9 . _ -` |
| `ADMIN_INIT_PASSWORD` | empty | 8–128 characters. Required while the database has no admin |
| `ADMIN_COOKIE_SECURE` | `false` | Set `true` when the Admin site runs over HTTPS |
| `SECRETS_ENCRYPTION_KEY` | empty | 32 bytes in base64. When empty, secrets cannot be saved on the Admin site |
| `CORS_ALLOWED_ORIGINS` | empty | Origins of web games, comma separated; `*` means any origin |
| `TRUST_PROXY_HEADERS` | `false` | Take the client IP from `X-Forwarded-For`. Enable only behind a reverse proxy. Does not apply to the `/internal` port |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |

`TEST_DATABASE_URL` and `ADMIN_API_PROXY_TARGET` are used only for [development](../development/setup-and-testing.md).
