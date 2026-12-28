# Get data of several players

[Service API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /internal/users/data/batch/read`

Reads the data of up to 20 players in one game.

## Authentication

A `SECRET_KEY` as `Authorization: Bearer <SECRET_KEY>`. The player's token is never used as the header.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `game_code` | body | string | yes | Game code declared on the Admin **Games** page. Not case-sensitive. |
| `user_ids` | body | string array | yes | Player IDs. Only the first 20 are read. The whole body is at most 64 KB. |

## Request

```http
POST /internal/users/data/batch/read HTTP/1.1
Host: <service-host>
Authorization: Bearer <SECRET_KEY>
Content-Type: application/json

{"game_code": "chess", "user_ids": ["0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30", "7e1b9d42-3a6f-4c08-b5d1-94f2e8a0c613"]}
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
      "success": true,
      "error_code": "",
      "error_message": "",
      "data": {"user_data": {"mmr": 1516}, "version": 4}
    },
    {
      "user_id": "7e1b9d42-3a6f-4c08-b5d1-94f2e8a0c613",
      "success": false,
      "error_code": "NOT_FOUND",
      "error_message": "player not found",
      "data": null
    }
  ]
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `[i].user_id` | string | The ID you sent, in the same order. |
| `[i].success` | boolean | **Check it for every element.** |
| `[i].error_code` | string | `""` on success. |
| `[i].error_message` | string | `""` on success. |
| `[i].data.user_data` | object | `{}` if nothing is saved. |
| `[i].data.version` | integer | `0` if nothing is saved. |

## Item error codes

These appear inside an element of `data`, while the request itself returns HTTP 200.

| `error_code` | When | What to do |
|---|---|---|
| `NOT_FOUND` | The player does not exist, `user_id` is not a UUID, or it is missing. | Drop the element. |
| `ACCOUNT_ARCHIVED` | The player asked to delete the account. | Drop the element. |
| `VALIDATION_ERROR` | The ID appears earlier in the list. Only the first copy is read. | Use the first result. |
| `BATCH_LIMIT_EXCEEDED` | Element 21 or later. It was not processed. | Send it again in a later request. |
| `INTERNAL_ERROR` | Server error for this element only. | Retry this element later. |

## Request errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `UNAUTHORIZED` | The key is missing, wrong, disabled or deleted. | Check the configured key. Do not retry with the same one. |
| 400 | `INVALID_REQUEST` | Invalid JSON, body over 64 KB, or `game_code` or `user_ids` missing or empty. | Fix the caller. |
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
  "error_message": "at least one user is required",
  "data": null
}
```

## Related

- [Save data of several players](put-user-data-batch.md): `PUT /internal/users/data/batch`
- [Get a player's data](get-user-data.md): `POST /internal/users/data/read`
