# Authenticate several players

[Service API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /internal/users/authenticate/batch`

Checks up to 20 player tokens in a single call, for example when a lobby fills.

## Authentication

A `SECRET_KEY` as `Authorization: Bearer <SECRET_KEY>`. The player's token is never used as the header.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `game_code` | body | string | no | One game for all tokens. Not case-sensitive. See [without a game code](#without-a-game-code). |
| `access_tokens` | body | string array | yes | At least one token. Only the first 20 are processed. The whole body is at most 64 KB. |
| `read_user_data` | body | boolean | no | `true` also returns the data of every player in this game. Needs `game_code`. Default `false`. |

### Without a game code

If `game_code` is missing or empty, only the tokens and global bans are checked:

- A player banned from a single game is **not** rejected.
- `NOT_FOUND` and `GAME_DISABLED` are never returned.
- `read_user_data: true` refuses the whole request with `INVALID_REQUEST`, because data is stored per game.

## Request

```http
POST /internal/users/authenticate/batch HTTP/1.1
Host: <service-host>
Authorization: Bearer <SECRET_KEY>
Content-Type: application/json

{"game_code": "chess", "access_tokens": ["<token_of_player_1>", "<expired_token>"]}
```

## Response

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{
  "success": true,
  "error_code": "",
  "error_message": "",
  "data": [
    {
      "success": true,
      "error_code": "",
      "error_message": "",
      "data": {
        "user_id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30",
        "session_id": "8d1b6c40-2f97-4a3e-b0c5-6e9a1d4f7b22"
      }
    },
    {
      "success": false,
      "error_code": "INVALID_TOKEN",
      "error_message": "Your session is invalid or expired. Please sign in again.",
      "data": null
    }
  ]
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `[i]` | object | Result for `access_tokens[i]`, in the same order. The token is not echoed back. |
| `[i].success` | boolean | **Check it for every element.** HTTP 200 does not mean every player passed. |
| `[i].error_code` | string | `""` on success. |
| `[i].error_message` | string | `""` on success. |
| `[i].data.user_id` | string (UUID) | Player ID. `data` is `null` on failure. |
| `[i].data.session_id` | string (UUID) | Sign-in session, used to [check the player's status](check-player-status.md) later. |
| `[i].data.user_data` | object | Only with `read_user_data`. The stored JSON object, `{}` if there is none. |
| `[i].data.user_data_version` | integer | Only with `read_user_data`. `0` if there is no data. Send it as `version` when you [save the data](put-user-data-batch.md). |

With `"read_user_data": true`, a successful element looks like this:

```json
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

## Item error codes

These appear inside an element of `data`, while the request itself returns HTTP 200.

| `error_code` | When | What to do |
|---|---|---|
| `INVALID_TOKEN` | The token is wrong, empty, expired or revoked. | Reject this player. |
| `USER_BANNED` | Banned globally, or from the game in `game_code`. `error_message` holds the reason; `data` is `null`. | Reject this player. |
| `VALIDATION_ERROR` | The token appears earlier in the list. Only the first copy is processed. `data` is `{"field": "access_token"}`. | Use the first result. |
| `INVALID_REQUEST` | The element is not a string. | Fix the caller. |
| `BATCH_LIMIT_EXCEEDED` | Element 21 or later. It was not processed. | Send it again in a later request. |
| `INTERNAL_ERROR` | Server error for this element only. | Retry this element later. |

## Request errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `UNAUTHORIZED` | The key is missing, wrong, disabled or deleted. | Check the configured key. Do not retry with the same one. |
| 400 | `INVALID_REQUEST` | Invalid JSON, body over 64 KB, no tokens, or `read_user_data` is `true` without `game_code`. | Fix the caller. |
| 404 | `NOT_FOUND` | No game has this code. | Check the configured game code. |
| 403 | `GAME_DISABLED` | The game is switched off. | Stop serving the game; retry much later. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "INVALID_REQUEST",
  "error_message": "access_tokens is required",
  "data": null
}
```

## Related

- [Authenticate a player](authenticate-user.md): `POST /internal/users/authenticate`
- [Check the status of several players](check-players-status-batch.md): `POST /internal/users/status/batch`
- [Get data of several players](get-user-data-batch.md): `POST /internal/users/data/batch/read`
