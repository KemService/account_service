# Sign out one device

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/auth/sessions/revoke`

Revokes one session from the [session list](list-sessions.md).

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `session_id` | body | string (UUID) | yes | Session ID. |

## Request

```http
POST /api/v1/auth/sessions/revoke HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"session_id": "9c6e2d81-4f0a-4b35-a7c9-1e8d5b0f4a26"}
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
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, or `session_id` is missing. | Fix the request. This is a client bug. |
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 404 | `NOT_FOUND` | No session of this player has that ID. | Reload the session list. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 404 Not Found
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "NOT_FOUND",
  "error_message": "session not found",
  "data": null
}
```

## Notes

- Revoking the current session is the same as [logging out](logout.md).

## Related

- [List sessions](list-sessions.md): `GET /api/v1/auth/sessions`
- [Sign out all other devices](delete-other-sessions.md): `DELETE /api/v1/auth/sessions`
