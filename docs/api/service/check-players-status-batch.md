# Check the status of several players

[Service API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /internal/users/status/batch`

Checks up to 20 authenticated players of one game in a single call, for example everyone in a room. See [check a player's status](check-player-status.md) for what is checked.

## Authentication

A `SECRET_KEY` as `Authorization: Bearer <SECRET_KEY>`.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `game_code` | body | string | yes | One game for all players. Not case-sensitive. |
| `items` | body | object array | yes | At least one element. Only the first 20 are processed. The whole body is at most 64 KB. |
| `items[i].user_id` | body | string (UUID) | yes | `user_id` returned by authenticate. |
| `items[i].session_id` | body | string (UUID) | yes | `session_id` returned by authenticate. |
| `read_user_data` | body | boolean | no | `true` also returns the data of every player in this game. Default `false`. |

## Request

```http
POST /internal/users/status/batch HTTP/1.1
Host: <service-host>
Authorization: Bearer <SECRET_KEY>
Content-Type: application/json

{"game_code": "chess", "items": [
  {"user_id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30", "session_id": "8d1b6c40-2f97-4a3e-b0c5-6e9a1d4f7b22"},
  {"user_id": "5a7e1c93-4d28-4f60-8b1a-c3e9d0246f75", "session_id": "f2c84a17-9e05-4b6d-a3f8-70d1b5e6c249"}
]}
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
      "user_id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30",
      "session_id": "8d1b6c40-2f97-4a3e-b0c5-6e9a1d4f7b22",
      "success": true,
      "error_code": "",
      "error_message": "",
      "data": {
        "user_id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30",
        "session_id": "8d1b6c40-2f97-4a3e-b0c5-6e9a1d4f7b22"
      }
    },
    {
      "user_id": "5a7e1c93-4d28-4f60-8b1a-c3e9d0246f75",
      "session_id": "f2c84a17-9e05-4b6d-a3f8-70d1b5e6c249",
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
| `[i]` | object | Result for `items[i]`, in the same order. |
| `[i].user_id`, `[i].session_id` | string | The values you sent. |
| `[i].success` | boolean | **Check it for every element.** HTTP 200 does not mean every player passed. |
| `[i].error_code` | string | `""` on success. |
| `[i].error_message` | string | `""` on success. |
| `[i].data` | object or null | `user_id` and `session_id` on success, `null` on failure. |
| `[i].data.user_data` | object | Only with `read_user_data`. The stored JSON object, `{}` if there is none. |
| `[i].data.user_data_version` | integer | Only with `read_user_data`. `0` if there is no data. Send it as `version` when you [save the data](put-user-data-batch.md). |

With `"read_user_data": true`, a successful element looks like this:

```json
{
  "user_id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30",
  "session_id": "8d1b6c40-2f97-4a3e-b0c5-6e9a1d4f7b22",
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
| `NOT_FOUND` | The player does not exist, or `user_id` is missing or not a UUID. | Disconnect this player. |
| `ACCOUNT_ARCHIVED` | The player asked to delete the account. | Disconnect this player. |
| `INVALID_TOKEN` | The session is not this player's, or was signed out, revoked or has expired. | Disconnect this player. |
| `USER_BANNED` | Banned globally or from this game. `error_message` holds the reason. | Disconnect this player. |
| `VALIDATION_ERROR` | The same pair appears earlier in the list. `data` is `{"field": "session_id"}`. | Use the first result. |
| `INVALID_REQUEST` | The element is not an object with string values, or has no `session_id`. | Fix the caller. |
| `BATCH_LIMIT_EXCEEDED` | Element 21 or later. It was not processed. | Send it again in a later request. |
| `INTERNAL_ERROR` | Server error for this element only. | Retry this element later. |

## Request errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `UNAUTHORIZED` | The key is missing, wrong, disabled or deleted. | Check the configured key. Do not retry with the same one. |
| 400 | `INVALID_REQUEST` | Invalid JSON, body over 64 KB, no `game_code` or no items. | Fix the caller. |
| 404 | `NOT_FOUND` | No game has this code. | Check the configured game code. |
| 403 | `GAME_DISABLED` | The game is switched off. | Stop serving the game. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

## Related

- [Check a player's status](check-player-status.md): `POST /internal/users/status`
- [Authenticate several players](authenticate-users-batch.md): `POST /internal/users/authenticate/batch`
