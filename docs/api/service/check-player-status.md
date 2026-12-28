# Check a player's status

[Service API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /internal/users/status`

Checks that a player you already authenticated is still signed in and may still play, without their access token. It can also return the player's data for that game. Call it from time to time on long connections.

This is not a way to sign a player in: `user_id` and `session_id` do not prove who is connecting. Use [authenticate](authenticate-user.md) for that, and keep the two values it returns.

## Authentication

A `SECRET_KEY` as `Authorization: Bearer <SECRET_KEY>`.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `user_id` | body | string (UUID) | yes | `user_id` returned by authenticate. |
| `game_code` | body | string | yes | Game code declared on the Admin **Games** page. Not case-sensitive. |
| `session_id` | body | string (UUID) | yes | `session_id` returned by authenticate. |
| `read_user_data` | body | boolean | no | `true` also returns the data of this player in this game. Default `false`. |

## Request

```http
POST /internal/users/status HTTP/1.1
Host: <service-host>
Authorization: Bearer <SECRET_KEY>
Content-Type: application/json

{"user_id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30", "session_id": "8d1b6c40-2f97-4a3e-b0c5-6e9a1d4f7b22", "game_code": "chess"}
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
| `user_id` | string (UUID) | The player ID. |
| `session_id` | string (UUID) | The sign-in session. |
| `user_data` | object | Only with `read_user_data`. The stored JSON object, `{}` if there is none. |
| `user_data_version` | integer | Only with `read_user_data`. `0` if there is no data. Send it as `version` when you [save the data](put-user-data.md). |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `UNAUTHORIZED` | The key is missing, wrong, disabled or deleted. | Check the configured key. Do not retry with the same one. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, a field has the wrong JSON type, or `user_id`, `session_id` or `game_code` is missing. | Fix the caller. |
| 404 | `NOT_FOUND` | The player does not exist, `user_id` is not a UUID, or no game has this code. `error_message` tells which. | Disconnect an unknown player; check the configured game code. |
| 403 | `ACCOUNT_ARCHIVED` | The player asked to delete the account. | Disconnect the player. |
| 403 | `INVALID_TOKEN` | The session is not this player's, or was signed out, revoked or has expired. | Disconnect the player; the client signs in again. |
| 403 | `GAME_DISABLED` | The game is switched off. | Disconnect the player. |
| 403 | `USER_BANNED` | Banned globally or from this game. `error_message` holds the reason. | Disconnect the player and show the message. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

## Notes

- Checks run in this order, and the first failure is returned: key, parameters, player, session, game, ban.
- On every error `data` is `null`.
- A session stays the same when the client refreshes its tokens. It ends on sign-out, revocation (including a password change on another device), or when its refresh token expires. An expired access token alone does not end it.
- Nothing is pushed to your service: a ban or sign-out is seen at your next check.

## Related

- [Check several players](check-players-status-batch.md): `POST /internal/users/status/batch`
- [Authenticate a player](authenticate-user.md): `POST /internal/users/authenticate`
