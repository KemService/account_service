# Installation

## Requirements

- Docker with Docker Compose.
- Three free ports: `PUBLIC_PORT` (players), `ADMIN_PORT` (Admin), `INTERNAL_PORT` (game services). See [Configuration](configuration.md) for the defaults.

Without Docker you need Go, Node and PostgreSQL in the [versions in use](../development/dependencies.md).

## Running with Docker Compose

```powershell
Copy-Item .env.example .env
```

Edit `.env` before running:

- Change every `change_me` value. `POSTGRES_PASSWORD` may contain only letters and digits because it is inserted into the connection string.
- Set `ADMIN_INIT_PASSWORD` (8–128 characters). It is empty in the sample, and the service does not start without it while the database has no admin.
- Set `SECRETS_ENCRYPTION_KEY` now (needed to save the App Secret, Apple private key and SMTP password). Generate it with:

```powershell
openssl rand -base64 32
```

Start:

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml up -d --build
```

Check (`<PUBLIC_URL>` is the address of the player API):

```powershell
curl.exe <PUBLIC_URL>/healthz
```

The service creates the schema itself when the database is empty. If you have `make`, use `make up` and `make down`.

## First sign-in

1. Open `<ADMIN_URL>` and sign in with `ADMIN_INIT_USER` / `ADMIN_INIT_PASSWORD`. This root account is created only when there is no admin yet: editing `.env` later does not change the password.
2. Change the password under **My account → Change password**.
3. Add a game under **Management → Games**.
4. Create a key for a game service under **Management → Service keys**.

Details: [Games and Service keys](../admin/games-and-keys.md), [Service API](../api/service/README.md).

## Running without Docker

You need an empty PostgreSQL database. Build the Admin site, then run the service from the repository root:

```powershell
npm --prefix web/admin ci
```

```powershell
npm --prefix web/admin run build
```

```powershell
$env:DATABASE_URL='postgres://<db-user>:<db-password>@<db-host>:<db-port>/<db-name>?sslmode=disable'; $env:ADMIN_INIT_PASSWORD='<root password>'; go run ./cmd/account
```

The service does not read the `.env` file itself: set the environment variables in the shell or process manager. `ADMIN_INIT_PASSWORD` is required while the database has no admin.
