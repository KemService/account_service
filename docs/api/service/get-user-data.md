# Get a player's data

[Service API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`GET /internal/users/{user_id}/data/{game_code}`

Reads one player's JSON data for one game. No player token is needed.

## Authentication

A `SECRET_KEY` as `Authorization: Bearer <SECRET_KEY>`. The player's token is never used as the header.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `user_id` | path | string (UUID) | yes | Player ID, from [authenticate](authenticate-user.md). |
| `game_code` | path | string | yes | Game code declared on the Admin **Games** page. |

## Request

```http
GET /internal/users/0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30/data/chess HTTP/1.1
Host: <service-host>
Authorization: Bearer <SECRET_KEY>
```

## Response

**Saved data**

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{
  "success": true,
  "error_code": "",
  "error_message": "",
  "data": {"user_data": {"mmr": 1500, "skin": "gold"}, "version": 3}
}
```

**Nothing saved yet**

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{
  "success": true,
  "error_code": "",
  "error_message": "",
  "data": {"user_data": {}, "version": 0}
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `user_data` | object | The stored JSON object. `{}` if there is none. |
| `version` | integer | Increases by 1 on each write. `0` if there is no data. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `UNAUTHORIZED` | The key is missing, wrong, disabled or deleted. | Check the configured key. Do not retry with the same one. |
| 404 | `NOT_FOUND` | `user_id` is not a UUID, the player does not exist, or no game has this code. `error_message` tells which. | Check the ID and the game code. |
| 403 | `GAME_DISABLED` | The game is switched off. | Stop serving the game. |
| 403 | `ACCOUNT_ARCHIVED` | The player asked to delete the account. `data` holds `archived_at` and `deletable_at`. | Skip this player. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 404 Not Found
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "NOT_FOUND",
  "error_message": "player not found",
  "data": null
}
```

## Notes

- Banned players can still be read.
- **Do not trust the contents.** The player's client can write any value to the same object.

## Related

- [Save a player's data](put-user-data.md): `PUT /internal/users/{user_id}/data/{game_code}`
- [Get data of several players](get-user-data-batch.md): `GET /internal/data/{game_code}`
