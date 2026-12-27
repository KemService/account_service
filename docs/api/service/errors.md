# Service API: error codes

[Service API](README.md) · [All endpoints](endpoints.md)

Branch on `error_code`, never on `error_message`.

## Request errors

The whole request failed. The HTTP status is not 2xx and nothing was done.

| `error_code` | HTTP | Meaning | What to do | Returned by |
|---|---|---|---|---|
| `INVALID_REQUEST` | 400 | The request is malformed, incomplete or too large. | Fix the caller. | [authenticate-user](authenticate-user.md), [authenticate-users-batch](authenticate-users-batch.md), [get-user-data](get-user-data.md), [put-user-data](put-user-data.md), [get-user-data-batch](get-user-data-batch.md), [put-user-data-batch](put-user-data-batch.md), [check-player-status](check-player-status.md), [check-players-status-batch](check-players-status-batch.md) |
| `VALIDATION_ERROR` | 400 | A value is not acceptable. `data.field` names it. | Fix the data. | [put-user-data](put-user-data.md) |
| `UNAUTHORIZED` | 401 | Your `SECRET_KEY` is missing, wrong, disabled or deleted. | Fix the configuration; do not retry. | [authenticate-user](authenticate-user.md), [authenticate-users-batch](authenticate-users-batch.md), [get-user-data](get-user-data.md), [put-user-data](put-user-data.md), [get-user-data-batch](get-user-data-batch.md), [put-user-data-batch](put-user-data-batch.md), [check-player-status](check-player-status.md), [check-players-status-batch](check-players-status-batch.md) |
| `INVALID_TOKEN` | 403 | The **player's** token or session is wrong, expired or revoked. | Reject the player. | [authenticate-user](authenticate-user.md), [check-player-status](check-player-status.md) |
| `USER_BANNED` | 403 | The player is banned globally or from the game. | Reject the player. | [authenticate-user](authenticate-user.md), [check-player-status](check-player-status.md) |
| `ACCOUNT_ARCHIVED` | 403 | The player asked to delete the account. | Skip the player. | [get-user-data](get-user-data.md), [put-user-data](put-user-data.md), [check-player-status](check-player-status.md) |
| `GAME_DISABLED` | 403 | The game is switched off. | Stop serving the game. | [authenticate-user](authenticate-user.md), [authenticate-users-batch](authenticate-users-batch.md), [get-user-data](get-user-data.md), [put-user-data](put-user-data.md), [get-user-data-batch](get-user-data-batch.md), [put-user-data-batch](put-user-data-batch.md), [check-player-status](check-player-status.md), [check-players-status-batch](check-players-status-batch.md) |
| `NOT_FOUND` | 404 | Unknown game, player or URL. | Check IDs and configuration. | [authenticate-user](authenticate-user.md), [authenticate-users-batch](authenticate-users-batch.md), [get-user-data](get-user-data.md), [put-user-data](put-user-data.md), [get-user-data-batch](get-user-data-batch.md), [put-user-data-batch](put-user-data-batch.md), [check-player-status](check-player-status.md), [check-players-status-batch](check-players-status-batch.md) |
| `DATA_CONFLICT` | 409 | `version` is out of date. `data` is the current copy. | Merge and write again. | [put-user-data](put-user-data.md) |
| `INTERNAL_ERROR` | 500 | Server error. | Retry later; report `X-Request-Id`. | any endpoint |
| `SERVICE_UNAVAILABLE` | 503 | The database is not ready. | Retry later. | [health](health.md) |

An unknown URL or method returns 404 `NOT_FOUND`.

## Element errors (batch endpoints)

The request returned HTTP 200, and one element of `data` has `success: false`.

| `error_code` | Meaning | Returned by |
|---|---|---|
| `INVALID_REQUEST` | The element has the wrong JSON type. | [authenticate-users-batch](authenticate-users-batch.md), [put-user-data-batch](put-user-data-batch.md), [check-players-status-batch](check-players-status-batch.md) |
| `VALIDATION_ERROR` | The element is repeated, or its data or version is invalid. | [authenticate-users-batch](authenticate-users-batch.md), [get-user-data-batch](get-user-data-batch.md), [put-user-data-batch](put-user-data-batch.md), [check-players-status-batch](check-players-status-batch.md) |
| `INVALID_TOKEN` | The player's token or session is not valid. | [authenticate-users-batch](authenticate-users-batch.md), [check-players-status-batch](check-players-status-batch.md) |
| `USER_BANNED` | The player is banned. | [authenticate-users-batch](authenticate-users-batch.md), [check-players-status-batch](check-players-status-batch.md) |
| `ACCOUNT_ARCHIVED` | The player asked to delete the account. | [get-user-data-batch](get-user-data-batch.md), [put-user-data-batch](put-user-data-batch.md), [check-players-status-batch](check-players-status-batch.md) |
| `NOT_FOUND` | Unknown player. | [get-user-data-batch](get-user-data-batch.md), [put-user-data-batch](put-user-data-batch.md), [check-players-status-batch](check-players-status-batch.md) |
| `DATA_CONFLICT` | `version` is out of date; `data` is the current copy. | [put-user-data-batch](put-user-data-batch.md) |
| `BATCH_LIMIT_EXCEEDED` | Element 21 or later: not processed, send it again. | [authenticate-users-batch](authenticate-users-batch.md), [get-user-data-batch](get-user-data-batch.md), [put-user-data-batch](put-user-data-batch.md), [check-players-status-batch](check-players-status-batch.md) |
| `INTERNAL_ERROR` | Server error for this element. | [authenticate-users-batch](authenticate-users-batch.md), [get-user-data-batch](get-user-data-batch.md), [put-user-data-batch](put-user-data-batch.md), [check-players-status-batch](check-players-status-batch.md) |
