# Save a player's data

[Service API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`PUT /internal/users/data`

Replaces the **whole** JSON object of one player for one game. It is not a merge.

## Authentication

A `SECRET_KEY` as `Authorization: Bearer <SECRET_KEY>`. The player's token is never used as the header.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `user_id` | body | string (UUID) | yes | Player ID, from [authenticate](authenticate-user.md). |
| `game_code` | body | string | yes | Game code declared on the Admin **Games** page. Not case-sensitive. |
| `user_data` | body | object | yes | A JSON object. Size limit per game (default 512 KB, at most 1024 KB), measured without whitespace. No `\u0000` characters. |
| `version` | body | integer | yes | The version you last read; `0` if there is no data yet. |

## Request

```http
PUT /internal/users/data HTTP/1.1
Host: <service-host>
Authorization: Bearer <SECRET_KEY>
Content-Type: application/json

{"user_id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30", "game_code": "chess", "user_data": {"mmr": 1516, "skin": "gold"}, "version": 3}
```

## Response

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{
  "success": true,
  "error_code": "",
  "error_message": "",
  "data": {"user_data": {"mmr": 1516, "skin": "gold"}, "version": 4}
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `user_data` | object | The data just saved. Key order is not guaranteed. |
| `version` | integer | The new version. Use it for the next write. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `UNAUTHORIZED` | The key is missing, wrong, disabled or deleted. | Check the configured key. Do not retry with the same one. |
| 400 | `VALIDATION_ERROR` | `data.field` = `user_data` (not an object, too large, or cannot be stored) or `version` (missing or negative). | Fix the data. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, is larger than 2 MB, or `user_id` or `game_code` is missing. | Fix the caller. |
| 404 | `NOT_FOUND` | `user_id` is not a UUID, the player does not exist, or no game has this code. `error_message` tells which. | Check the ID and the game code. |
| 403 | `GAME_DISABLED` | The game is switched off. | Stop serving the game. |
| 403 | `ACCOUNT_ARCHIVED` | The player asked to delete the account. `data` holds `archived_at` and `deletable_at`. | Skip this player. |
| 409 | `DATA_CONFLICT` | `version` is out of date. Nothing was written. `data` holds the current `user_data` and `version`. | Apply your change to the returned data and write again with its `version`. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 409 Conflict
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "DATA_CONFLICT",
  "error_message": "user_data was changed since this version, merge with the current data and retry",
  "data": {"user_data": {"mmr": 1500, "skin": "silver"}, "version": 5}
}
```

## Notes

- Banned players can still be written, so a match that ends after a ban is saved.
- Every active key can write every game.

## Related

- [Get a player's data](get-user-data.md): `POST /internal/users/data/read`
- [Save data of several players](put-user-data-batch.md): `PUT /internal/users/data/batch`
