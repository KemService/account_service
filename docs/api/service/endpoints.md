# Service API: endpoints

[Service API](README.md) · [Error codes](errors.md)

Base URL: `<SERVICE_URL>` ([what it is](README.md#before-you-start)). "Key" means `Authorization: Bearer <SECRET_KEY>`.

## Authentication

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `POST` | `/internal/users/authenticate` | Key | Verify one player token; game and data are optional | [authenticate-user](authenticate-user.md) |
| `POST` | `/internal/users/authenticate/batch` | Key | Verify up to 20 player tokens; game and data are optional | [authenticate-users-batch](authenticate-users-batch.md) |
| `POST` | `/internal/users/status` | Key | Check one authenticated player, optionally with their data | [check-player-status](check-player-status.md) |
| `POST` | `/internal/users/status/batch` | Key | Check up to 20 authenticated players, optionally with their data | [check-players-status-batch](check-players-status-batch.md) |

## Player data

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `POST` | `/internal/users/data/read` | Key | Read one player's data | [get-user-data](get-user-data.md) |
| `PUT` | `/internal/users/data` | Key | Replace one player's data | [put-user-data](put-user-data.md) |
| `POST` | `/internal/users/data/batch/read` | Key | Read up to 20 players' data | [get-user-data-batch](get-user-data-batch.md) |
| `PUT` | `/internal/users/data/batch` | Key | Replace up to 20 players' data | [put-user-data-batch](put-user-data-batch.md) |

## Operations

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `GET` | `/healthz` | None | Check that the service is up | [health](health.md) |
