# List sessions

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`GET /api/v1/auth/sessions`

Lists the devices where the player is signed in, most recently used first.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

This endpoint takes no parameters and no request body.

## Request

```http
GET /api/v1/auth/sessions HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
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
      "id": "5a1f0c3e-2b7d-4c9a-8e14-6d0b9f3a2c71",
      "ip": "<client-ip>",
      "user_agent": "MyGame/1.4 (Android 16)",
      "created_at": "2026-01-15T09:30:00Z",
      "last_used_at": "2026-01-16T18:05:00Z",
      "expires_at": "2026-02-15T18:05:00Z",
      "current": true
    },
    {
      "id": "9c6e2d81-4f0a-4b35-a7c9-1e8d5b0f4a26",
      "ip": "<client-ip>",
      "user_agent": "MyGame/1.3 (iOS 19)",
      "created_at": "2026-01-02T11:00:00Z",
      "last_used_at": "2026-01-10T07:45:00Z",
      "expires_at": "2026-02-09T07:45:00Z",
      "current": false
    }
  ]
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `id` | string (UUID) | Session ID, used by [delete-session](delete-session.md). |
| `ip` | string | IP address at sign-in or at the last refresh. |
| `user_agent` | string | `User-Agent` of that request, at most 256 bytes. |
| `created_at` | string (RFC 3339) | When the device signed in. |
| `last_used_at` | string (RFC 3339) | Last activity, updated at most once a minute. |
| `expires_at` | string (RFC 3339) | When the refresh token expires. |
| `current` | boolean | `true` for the session making this request. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 403 Forbidden
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "USER_BANNED",
  "error_message": "Your account is banned permanently. Reason: cheating",
  "data": {"reason": "cheating", "expires_at": null}
}
```

## Notes

- Send a descriptive `User-Agent` so players can recognise their devices.

## Related

- [Sign out one device](delete-session.md): `POST /api/v1/auth/sessions/revoke`
- [Sign out all other devices](delete-other-sessions.md): `DELETE /api/v1/auth/sessions`
