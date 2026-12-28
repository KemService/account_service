# Check a played game

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/me/games/read`

Tells whether the player has played one game.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `game_code` | body | string | yes | Game to check. Not case-sensitive. |

## Request

```http
POST /api/v1/me/games/read HTTP/1.1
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
  "data": {"game_code": "chess", "played": true}
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `game_code` | string | Code of the game, in lowercase. |
| `played` | boolean | `true` once game data has been saved for this player in this game. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 400 | `INVALID_REQUEST` | The body is not a single JSON object or a field has the wrong JSON type, or `game_code` is missing. | Fix the request. This is a client bug. |
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 404 | `NOT_FOUND` | No game has this `game_code`. | Check the game code. |
| 403 | `GAME_DISABLED` | The game is switched off. | Tell the player the game is unavailable. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

## Notes

- "Played" means [game data](put-user-data.md) has been saved, by the client or by a game service. Signing in or reading data does not count.
- A ban from this game does not block the call.

## Related

- [List played games](list-played-games.md): `GET /api/v1/me/games`
