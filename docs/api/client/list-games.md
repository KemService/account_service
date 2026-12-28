# List games

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`GET /api/v1/games`

Returns every game that is switched on.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

This endpoint takes no parameters and no request body.

## Request

```http
GET /api/v1/games HTTP/1.1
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
  "data": {"items": [{"code": "chess", "name": "Chess"}]}
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `items` | array | Games sorted by name. Empty if there is none. |
| `items[].code` | string | The `game_code` to send to other endpoints. |
| `items[].name` | string | Name to show to the player. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

## Notes

- Switched-off games are not listed.
- A game the player is banned from is still listed; see [ban status](get-ban-status.md).
- The list is not paged.

## Related

- [List played games](list-played-games.md): `GET /api/v1/me/games`
