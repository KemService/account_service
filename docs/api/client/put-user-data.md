# Save game data

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`PUT /api/v1/me/data`

Replaces the **whole** JSON object for one game. It is not a merge: send every key you want to keep.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `game_code` | body | string | yes | Code of your game, given by the operator. Not case-sensitive. |
| `user_data` | body | object | yes | A JSON object. Size limit per game (default 512 KB, at most 1024 KB), measured without whitespace. No `\u0000` characters. |
| `version` | body | integer | yes | The version you last read; `0` if there is no data yet. |

## Request

```http
PUT /api/v1/me/data HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"game_code": "chess", "user_data": {"skin": "gold", "level": 8}, "version": 3}
```

## Response

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{
  "success": true,
  "error_code": "",
  "error_message": "",
  "data": {"user_data": {"level": 8, "skin": "gold"}, "version": 4}
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `user_data` | object | The data just saved. Key order is not guaranteed to match yours. |
| `version` | integer | The new version. Use it for the next write. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 400 | `VALIDATION_ERROR` | `data.field` = `user_data` (not an object, too large, or cannot be stored) or `version` (missing or negative). | Fix the data. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, is larger than 2 MB, or `game_code` is missing. | Fix the request. |
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned, or banned from this game. | Show `error_message`. |
| 404 | `NOT_FOUND` | No game has this `game_code`. | Check the game code configured in your client. |
| 403 | `GAME_DISABLED` | The game is switched off. | Tell the player the game is unavailable. |
| 409 | `DATA_CONFLICT` | `version` is out of date. Nothing was written. `data` holds the current `user_data` and `version`. | Merge your change into the returned data and write again with the returned `version`. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 409 Conflict
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "DATA_CONFLICT",
  "error_message": "user_data was changed since this version, merge with the current data and retry",
  "data": {"user_data": {"level": 7, "skin": "gold", "coins": 50}, "version": 5}
}
```

## Notes

- `version` only protects against overwriting newer data. It is not anti-cheat: the client can write any value.

## Related

- [Get game data](get-user-data.md): `POST /api/v1/me/data/read`
