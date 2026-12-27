# Service API: endpoints

[Service API](README.md) · [Error codes](errors.md)

Base URL: `<SERVICE_URL>` ([what it is](README.md#before-you-start)). "Key" means `Authorization: Bearer <SECRET_KEY>`.

## Authentication

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `POST` | `/internal/users/authenticate` | Key | Verify one player token, optionally with their data | [authenticate-user](authenticate-user.md) |
| `POST` | `/internal/users/authenticate/batch` | Key | Verify up to 20 player tokens, optionally with their data | [authenticate-users-batch](authenticate-users-batch.md) |
| `GET` | `/internal/users/{user_id}/status/{game_code}` | Key | Check one authenticated player, optionally with their data | [check-player-status](check-player-status.md) |
| `POST` | `/internal/status/{game_code}` | Key | Check up to 20 authenticated players, optionally with their data | [check-players-status-batch](check-players-status-batch.md) |

## Player data

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `GET` | `/internal/users/{user_id}/data/{game_code}` | Key | Read one player's data | [get-user-data](get-user-data.md) |
| `PUT` | `/internal/users/{user_id}/data/{game_code}` | Key | Replace one player's data | [put-user-data](put-user-data.md) |
| `GET` | `/internal/data/{game_code}` | Key | Read up to 20 players' data | [get-user-data-batch](get-user-data-batch.md) |
| `PUT` | `/internal/data/{game_code}` | Key | Replace up to 20 players' data | [put-user-data-batch](put-user-data-batch.md) |

## Operations

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `GET` | `/healthz` | None | Check that the service is up | [health](health.md) |
