# Get ban status

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/me/ban/read`

Tells the player whether they are banned: from the account, or also from one game. It answers even while the account is banned.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `game_code` | body | string | no | Game to check. Without it only the account ban is checked. Not case-sensitive. |

## Request

```http
POST /api/v1/me/ban/read HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"game_code": "chess"}
```

## Response

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{
  "success": true,
  "error_code": "",
  "error_message": "",
  "data": {"banned": true, "ban": {"scope": "game", "reason": "cheating", "expires_at": null}}
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `banned` | boolean | `true` while a ban applies. |
| `ban` | object or null | `null` when `banned` is `false`. |
| `ban.scope` | string | `account` (the whole account) or `game` (only the game asked about). |
| `ban.reason` | string | Reason given by the operator. |
| `ban.expires_at` | string (RFC 3339) or null | When the ban ends. `null` = permanent. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 400 | `INVALID_REQUEST` | The body is not a single JSON object or a field has the wrong JSON type. | Fix the request. This is a client bug. |
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 404 | `NOT_FOUND` | No game has this `game_code`. | Check the game code. |
| 403 | `GAME_DISABLED` | The game is switched off. | Tell the player the game is unavailable. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

## Notes

- If the account and the game are both banned, the account ban is returned.
- With several bans of the same scope, the one that lasts longest is returned.
- A banned account cannot sign in again: [login](login.md) returns `USER_BANNED` with `reason` and `expires_at`. Use this endpoint with a session that is still valid.
- Send `{}` to check the account only.

## Related

- [List bans](list-bans.md): `GET /api/v1/me/bans`
