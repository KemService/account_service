# List played games

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`GET /api/v1/me/games`

Returns every game the player has played.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

This endpoint takes no parameters and no request body.

## Request

```http
GET /api/v1/me/games HTTP/1.1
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
  "data": {"items": [{"code": "chess", "name": "Chess", "active": true, "last_saved_at": "2026-01-15T09:30:00Z"}]}
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `items` | array | Most recently saved first. Empty if there is none. |
| `items[].code` | string | Code of the game. |
| `items[].name` | string | Name of the game. |
| `items[].active` | boolean | `false` while the game is switched off. |
| `items[].last_saved_at` | string (RFC 3339) | When game data was last saved. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

## Notes

- "Played" means [game data](put-user-data.md) has been saved, by the client or by a game service.
- Switched-off games are included.
- The list is not paged.

## Related

- [Check a played game](get-played-game.md): `POST /api/v1/me/games/read`
- [List games](list-games.md): `GET /api/v1/games`
