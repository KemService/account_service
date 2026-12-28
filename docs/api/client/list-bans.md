# List bans

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`GET /api/v1/me/bans`

Returns all of the player's active bans, for the account and for every game. It answers even while the account is banned.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

This endpoint takes no parameters and no request body.

## Request

```http
GET /api/v1/me/bans HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
```

## Response

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{
  "success": true,
  "error_code": "",
  "error_message": "",
  "data": {
    "account": null,
    "games": [{"game_code": "chess", "name": "Chess", "reason": "cheating", "expires_at": "2026-02-01T00:00:00Z"}]
  }
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `account` | object or null | Ban of the whole account (`reason`, `expires_at`), or `null`. |
| `games` | array | Games the player is banned from, sorted by name. Empty if there is none. |
| `games[].game_code` | string | Code of the game. |
| `games[].name` | string | Name of the game. |
| `games[].reason` | string | Reason given by the operator. |
| `games[].expires_at` | string (RFC 3339) or null | When the ban ends. `null` = permanent. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

## Notes

- Lifted and expired bans are not listed.
- Each game appears once, with its ban that lasts longest.
- Games that are switched off are included.
- An account ban applies to every game, also those not in `games`.

## Related

- [Get ban status](get-ban-status.md): `POST /api/v1/me/ban/read`
