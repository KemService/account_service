# Log out

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/auth/logout`

Signs out this device. Both tokens of the current session stop working. Banned players can still call it.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

This endpoint takes no parameters and no request body.

## Request

```http
POST /api/v1/auth/logout HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
```

## Response

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{"success": true, "error_code": "", "error_message": "", "data": null}
```

`data` is `null`.

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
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

## Notes

- Delete the stored tokens whatever the result is.
- A guest token is not revoked by signing out.

## Related

- [Sign out all other devices](delete-other-sessions.md): `DELETE /api/v1/auth/sessions`
- [List sessions](list-sessions.md): `GET /api/v1/auth/sessions`
