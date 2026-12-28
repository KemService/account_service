# Remove the avatar

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`DELETE /api/v1/me/avatar`

Removes the player's avatar. It also succeeds when there is none.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

This endpoint takes no parameters and no request body.

## Request

```http
DELETE /api/v1/me/avatar HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
```

## Response

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{"success": true, "error_code": "", "error_message": "", "data": null}
```

`data` is `null`. [get-avatar](get-avatar.md) now returns 404 `NOT_FOUND`.

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 401 Unauthorized
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "INVALID_TOKEN",
  "error_message": "session is invalid or expired",
  "data": null
}
```

## Related

- [Upload an avatar](put-avatar.md): `PUT /api/v1/me/avatar`
- [Get the avatar](get-avatar.md): `GET /api/v1/me/avatar`
