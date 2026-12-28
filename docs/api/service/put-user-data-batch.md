# Save data of several players

[Service API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`PUT /internal/users/data/batch`

Writes the data of up to 20 players in one game, for example at the end of a match. Each player is written on its own: **this is not a transaction**, so some elements can succeed while others fail.

## Authentication

A `SECRET_KEY` as `Authorization: Bearer <SECRET_KEY>`. The player's token is never used as the header.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `game_code` | body | string | yes | Game code declared on the Admin **Games** page. Not case-sensitive. |
| `items` | body | array | yes | At least one element. Only the first 20 are written. The whole body is at most 40 MB. |
| `items[].user_id` | body | string (UUID) | yes | Player ID. |
| `items[].user_data` | body | object | yes | Whole JSON object, within the game's size limit. |
| `items[].version` | body | integer | yes | The version you last read; `0` if there is no data yet. |

## Request

```http
PUT /internal/users/data/batch HTTP/1.1
Host: <service-host>
Authorization: Bearer <SECRET_KEY>
Content-Type: application/json

{
  "game_code": "chess",
  "items": [
    {
      "user_id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30",
      "user_data": {"mmr": 1516},
      "version": 4
    },
    {
      "user_id": "7e1b9d42-3a6f-4c08-b5d1-94f2e8a0c613",
      "user_data": {"mmr": 1484},
      "version": 6
    }
  ]
}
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
      "data": {"user_data": {"mmr": 1516}, "version": 5}
    },
    {
      "user_id": "7e1b9d42-3a6f-4c08-b5d1-94f2e8a0c613",
      "success": false,
      "error_code": "DATA_CONFLICT",
      "error_message": "user_data was changed since this version, merge with the current data and retry",
      "data": {"user_data": {"mmr": 1500}, "version": 7}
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
| `[i].data` | object or null | Saved `user_data` and new `version`; on `DATA_CONFLICT` the current ones; `{"field": ...}` on `VALIDATION_ERROR`; otherwise `null`. |

## Item error codes

These appear inside an element of `data`, while the request itself returns HTTP 200.

| `error_code` | When | What to do |
|---|---|---|
| `DATA_CONFLICT` | `version` is out of date. `data` is the current copy. | Merge and resend this element. |
| `VALIDATION_ERROR` | Bad `user_data` or `version`, or `user_id` repeated (only the first copy is written). | Fix the element. |
| `NOT_FOUND` | The player does not exist, `user_id` is not a UUID, or it is missing. | Drop the element. |
| `ACCOUNT_ARCHIVED` | The player asked to delete the account. | Drop the element. |
| `INVALID_REQUEST` | The element has a valid `user_id` but another field has the wrong JSON type, for example `version` as a string. | Fix the element. |
| `BATCH_LIMIT_EXCEEDED` | Element 21 or later. It was not processed. | Send it again in a later request. |
| `INTERNAL_ERROR` | Server error for this element only. | Retry this element later. |

## Request errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `UNAUTHORIZED` | The key is missing, wrong, disabled or deleted. | Check the configured key. Do not retry with the same one. |
| 400 | `INVALID_REQUEST` | Invalid JSON, body over 40 MB, or `game_code` or `items` missing or empty. | Fix the caller. |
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

## Notes

- An element that is not an object has no `user_id`, so it is reported as `NOT_FOUND`.
- A request refused as a whole writes nothing.

## Related

- [Get data of several players](get-user-data-batch.md): `POST /internal/users/data/batch/read`
- [Save a player's data](put-user-data.md): `PUT /internal/users/data`
