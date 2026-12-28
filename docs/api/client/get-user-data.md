# Get game data

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/me/data/read`

Reads the player's JSON data for one game. Each game has its own object.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `game_code` | body | string | yes | Code of your game, given by the operator. Not case-sensitive. |

## Request

```http
POST /api/v1/me/data/read HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"game_code": "chess"}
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
  "data": {"user_data": {"skin": "gold", "level": 7}, "version": 3}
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
| `user_data` | object | The stored JSON object. `{}` if there is none yet. |
| `version` | integer | Increases by 1 on each write. `0` if there is no data yet. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, a field has the wrong JSON type, or `game_code` is missing. | Fix the request. This is a client bug. |
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned, or banned from this game. `data` holds `reason` and `expires_at`. | Show `error_message` to the player. |
| 404 | `NOT_FOUND` | No game has this `game_code`. | Check the game code configured in your client. |
| 403 | `GAME_DISABLED` | The game is switched off. | Tell the player the game is unavailable. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 403 Forbidden
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "USER_BANNED",
  "error_message": "You are banned from this game permanently. Reason: cheating",
  "data": {"reason": "cheating", "expires_at": null}
}
```

## Notes

- Keep `version`: you must send it when you write.
- Game services can also change this data, for example after a match. Read it again when you need fresh values.

## Related

- [Save game data](put-user-data.md): `PUT /api/v1/me/data`
