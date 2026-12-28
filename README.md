# account_service

A shared account and authentication service for multiple games: registration, sign-in (password, Google, Facebook, Apple, guest), profiles, per-game player data, bans and an Admin site. Written in Go, with data in PostgreSQL and a React Admin site.

> **Beta.** The current version is `1.0.0-beta`. The API and the database schema may still change between beta versions, and a schema change means recreating the database. Do not use it in production yet. See the [changelog](CHANGELOG.md).

| Address | For | Reachable by default from | Port setting |
|---|---|---|---|
| `<PUBLIC_URL>` | Game clients | anywhere | `PUBLIC_PORT` |
| `<ADMIN_URL>` | Admin site and API | this machine only | `ADMIN_PORT` |
| `<SERVICE_URL>` | Backend services (`/internal`), for example game servers | this machine only | `INTERNAL_PORT` |

Default values are listed in [Configuration](docs/operations/configuration.md).

## Quick start

You need Docker with Docker Compose.

```powershell
Copy-Item .env.example .env
```

In `.env`, change every `change_me` value and set `ADMIN_INIT_PASSWORD` (8–128 characters), then:

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml up -d --build
```

Open the Admin site at `<ADMIN_URL>`, sign in with `ADMIN_INIT_USER` / `ADMIN_INIT_PASSWORD`, add a game and give it a **game code**, then create a key under **Service keys**. Full steps: [Installation](docs/operations/install.md).

## Documentation

| You are | Start here |
|---|---|
| An operator: installation, configuration, deployment, scaling | [Operations](docs/operations.md) |
| An admin: players, bans, games, keys, sign-in, email | [Admin site](docs/admin.md) |
| A game client developer | [Game Client API](docs/api/client/README.md) |
| A backend service developer | [Service API](docs/api/service/README.md) |
| A contributor to this project | [Development](docs/development.md) |

## License

Apache-2.0. See [LICENSE](LICENSE).
