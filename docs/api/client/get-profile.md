# Get the profile

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`GET /api/v1/me`

Returns the profile of the signed-in player. The avatar has [its own endpoint](get-avatar.md).

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

This endpoint takes no parameters and no request body.

## Request

```http
GET /api/v1/me HTTP/1.1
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
  "data": {
    "id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30",
    "username": "alice",
    "display_name": "Alice",
    "email": "alice@example.com",
    "created_at": "2026-01-15T09:30:00Z",
    "email_verified": true,
    "is_guest": false
  }
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `id` | string (UUID) | Player ID. It never changes. |
| `username` | string | Lowercase login name. |
| `display_name` | string | Name to show in the game. May be empty. |
| `email` | string | Email address. May be empty. |
| `created_at` | string (RFC 3339) | When the account was created. |
| `email_verified` | boolean | `true` once the player has proven ownership of the email. |
| `is_guest` | boolean | `true` while the account can only sign in with a guest token. |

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

## Related

- [Update the profile](update-profile.md): `PATCH /api/v1/me`
- [Get the avatar](get-avatar.md): `GET /api/v1/me/avatar`
- [List sign-in methods](list-identities.md): `GET /api/v1/auth/identities`
