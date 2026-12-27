# Authenticate a player

[Service API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /internal/users/authenticate`

Checks a player's access token and returns the player ID and the session ID. If you send a game code, it also checks that game and can return the player's data for it. Call it when a player connects to your service, with the token the game client sent you.

## Authentication

A `SECRET_KEY` as `Authorization: Bearer <SECRET_KEY>`. The player's token is never used as the header.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `access_token` | body | string | yes | The player's access token. |
| `game_code` | body | string | no | Game code declared on the Admin **Games** page. See [without a game code](#without-a-game-code). |
| `read_user_data` | body | boolean | no | `true` also returns the data of this player in this game. Needs `game_code`. Default `false`. |

### Without a game code

If `game_code` is missing or empty, only the token and global bans are checked:

- A player banned from a single game is **not** rejected.
- `NOT_FOUND` and `GAME_DISABLED` are never returned.
- `read_user_data: true` is refused with `INVALID_REQUEST`, because data is stored per game.

To check a game later, [check the player's status](check-player-status.md).

## Request

```http
POST /internal/users/authenticate HTTP/1.1
Host: <service-host>
Authorization: Bearer <SECRET_KEY>
Content-Type: application/json

{"access_token": "<player_access_token>", "game_code": "chess"}
```

## Response

Without `read_user_data`:

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{
  "success": true,
  "error_code": "",
  "error_message": "",
  "data": {
    "user_id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30",
    "session_id": "8d1b6c40-2f97-4a3e-b0c5-6e9a1d4f7b22"
  }
}
```

With `"read_user_data": true`:

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{
  "success": true,
  "error_code": "",
  "error_message": "",
  "data": {
    "user_id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30",
    "session_id": "8d1b6c40-2f97-4a3e-b0c5-6e9a1d4f7b22",
    "user_data": {"mmr": 1500, "skin": "gold"},
    "user_data_version": 3
  }
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `user_id` | string (UUID) | The player ID. It never changes; use it as the key in your own storage. |
| `session_id` | string (UUID) | The sign-in session. It stays the same when the client refreshes its tokens. Keep it to [check the player's status](check-player-status.md) later. |
| `user_data` | object | Only with `read_user_data`. The stored JSON object, `{}` if there is none. |
| `user_data_version` | integer | Only with `read_user_data`. `0` if there is no data. Send it as `version` when you [save the data](put-user-data.md). |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `UNAUTHORIZED` | The key is missing, wrong, disabled or deleted. | Check the configured key. Do not retry with the same one. |
| 400 | `INVALID_REQUEST` | The body is not valid JSON, `access_token` is missing, or `read_user_data` is `true` without `game_code`. | Fix the caller. |
| 403 | `INVALID_TOKEN` | The player's token is wrong, expired or revoked. | Reject the player; the client refreshes and reconnects. |
| 404 | `NOT_FOUND` | No game has this code. | Check the configured game code. |
| 403 | `GAME_DISABLED` | The game is switched off. | Reject the player. |
| 403 | `USER_BANNED` | Banned globally, or from the game in `game_code`. `error_message` holds the reason. | Reject the player and show the message. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 403 Forbidden
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "INVALID_TOKEN",
  "error_message": "Your session is invalid or expired. Please sign in again.",
  "data": null
}
```

## Notes

- Checks run in this order, and the first failure is returned: key, body, token, game, ban. The game check is skipped without `game_code`.
- On every error `data` is `null`.
- A bad player token gives **403**; 401 always means your own key is wrong.
- To read the data again later, without the player's token, use [get a player's data](get-user-data.md).
- A token stays usable until it expires or is revoked. To enforce a new ban or logout on long sessions, [check the player's status](check-player-status.md) periodically.

## Related

- [Check a player's status](check-player-status.md): `GET /internal/users/{user_id}/status/{game_code}`
- [Authenticate several players](authenticate-users-batch.md): `POST /internal/users/authenticate/batch`
- [Get a player's data](get-user-data.md): `GET /internal/users/{user_id}/data/{game_code}`
